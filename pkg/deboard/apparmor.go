package deboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// CleanupAppArmorProfiles removes KubeArmor AppArmor profiles.
func CleanupAppArmorProfiles() (resultErr error) {
	defer func() {
		resultErr = appArmorCleanupError(resultErr)
	}()
	if runtime.GOOS != "linux" {
		return nil
	}
	loaded, loadedErr := os.ReadFile("/sys/kernel/security/apparmor/profiles")
	if loadedErr != nil && !os.IsNotExist(loadedErr) {
		return loadedErr
	}
	// Check that KubeArmor has stopped before removing its profiles.
	processes, err := os.ReadDir("/proc")
	if err != nil {
		return err
	}
	for _, process := range processes {
		if _, err := strconv.Atoi(process.Name()); err != nil {
			continue
		}
		name, err := os.ReadFile(filepath.Join("/proc", process.Name(), "comm"))
		if os.IsNotExist(err) {
			continue
		} else if err != nil {
			return err
		}
		if strings.EqualFold(strings.TrimSpace(string(name)), "kubearmor") {
			return fmt.Errorf("AppArmor cleanup skipped: KubeArmor is still running")
		}
	}

	profiles, err := os.ReadDir("/etc/apparmor.d")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var failures []error
	for _, profile := range profiles {
		if !profile.Type().IsRegular() {
			continue
		}
		path := filepath.Join("/etc/apparmor.d", profile.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !strings.Contains(strings.ToLower(profile.Name()+string(content)), "kubearmor") {
			continue
		}
		needsUnload := loadedErr != nil
		if loadedErr == nil {
			names, err := exec.Command("apparmor_parser", "-N", path).CombinedOutput()
			if err != nil {
				failures = append(failures, fmt.Errorf("reading %s: %w: %s", path, err, names))
				continue
			}
			for _, name := range strings.Split(strings.TrimSpace(string(names)), "\n") {
				needsUnload = needsUnload || strings.Contains("\n"+string(loaded), "\n"+name+" (")
			}
		}
		if needsUnload {
			if output, err := exec.Command("apparmor_parser", "-R", path).CombinedOutput(); err != nil {
				failures = append(failures, fmt.Errorf("unloading %s: %w: %s", path, err, output))
				continue
			}
		}
		if err := os.Remove(path); err != nil {
			failures = append(failures, err)
		}
	}
	// Also unload KubeArmor profiles that no longer have a file.
	loaded, err = os.ReadFile("/sys/kernel/security/apparmor/profiles")
	if os.IsNotExist(err) {
		return errors.Join(failures...)
	} else if err != nil {
		return errors.Join(append(failures, err)...)
	}
	for _, line := range strings.Split(string(loaded), "\n") {
		index := strings.LastIndex(line, " (")
		if index < 0 || !strings.Contains(strings.ToLower(line[:index]), "kubearmor") {
			continue
		}
		name := line[:index]
		command := exec.Command("apparmor_parser", "-R")
		command.Stdin = strings.NewReader("profile " + strconv.Quote(name) + " {}\n")
		if output, err := command.CombinedOutput(); err != nil {
			failures = append(failures, fmt.Errorf("unloading %s: %w: %s", name, err, output))
		}
	}
	return errors.Join(failures...)
}

type appArmorPermissionError struct {
	cause error
}

func (e *appArmorPermissionError) Error() string {
	return "Tried removing KubeArmor AppArmor profiles but got permission denied. Please run on the host with sudo:\n  sudo knoxctl vm cleanup --apparmor-profile"
}

func (e *appArmorPermissionError) Unwrap() error {
	return e.cause
}

func appArmorCleanupError(err error) error {
	if errors.Is(err, os.ErrPermission) {
		return &appArmorPermissionError{cause: err}
	}
	return err
}
