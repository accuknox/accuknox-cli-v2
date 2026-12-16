package deboard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	cm "github.com/accuknox/accuknox-cli-v2/pkg/common"
	"github.com/accuknox/accuknox-cli-v2/pkg/onboard"
	"github.com/moby/moby/client"
)

// CleanupAgentFiles removes known installation files after deboarding.
func CleanupAgentFiles(ctx context.Context, output io.Writer, dryRun bool) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("agent file cleanup is only supported on Linux")
	}
	configPath, err := cm.GetDefaultConfigPath()
	if err != nil {
		return err
	}
	paths := []string{configPath, filepath.Join(cm.SystemdKnoxctlDir, cm.KnoxctlConfigFilename),
		cm.RRAPath, cm.ImageScanConfigPath, "/opt/omni", "/var/lib/knoxctl/vm-scan",
		"/var/lib/accuknox-omni", "/usr/local/bin/omni", "/var/lib/systemd/timers/stamp-omni.timer"}
	units := []string{"omni.service", "omni.timer", cm.RRA + ".service", cm.RRA + ".timer", cm.Imagescan + ".service", cm.Imagescan + ".timer"}
	config := new(onboard.ClusterConfig)
	config.CreateSystemdServiceObjects()
	for _, agent := range config.SystemdServiceObjects {
		if agent.ServiceName == "" {
			continue
		}
		units = append(units, agent.ServiceName)
		paths = append(paths, agent.AgentDir, filepath.Join(cm.LogrotateDir, agent.PackageName))
	}
	for _, unit := range units {
		for _, dir := range []string{cm.SystemdDir, onboard.VMScannerSystemdDirectory, "/etc/systemd/system"} {
			paths = append(paths, filepath.Join(dir, unit))
		}
	}
	if !dryRun {
		if err := checkAgentsStopped(ctx, units); err != nil {
			return err
		}
	}
	var failures []error
	found := false
	seen := make(map[string]bool)
	for _, path := range paths {
		path = filepath.Clean(path)
		if seen[path] {
			continue
		}
		seen[path] = true
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			continue
		} else if err != nil {
			failures = append(failures, err)
			continue
		}
		found = true
		if dryRun {
			fmt.Fprintf(output, "Would remove %s\n", path)
			continue
		}
		if err := os.RemoveAll(path); err != nil {
			failures = append(failures, cm.FileRemovalError(err, path, true))
		} else {
			fmt.Fprintf(output, "Removed %s\n", path)
		}
	}
	if !found && len(failures) == 0 {
		fmt.Fprintln(output, "No residual agent files found.")
	}
	if !dryRun {
		if _, err := os.Stat("/run/systemd/system"); err == nil {
			if result, err := exec.CommandContext(ctx, "systemctl", "daemon-reload").CombinedOutput(); err != nil {
				failures = append(failures, fmt.Errorf("reloading systemd: %w: %s", err, result))
			}
		}
	}
	return errors.Join(failures...)
}

func checkAgentsStopped(ctx context.Context, units []string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		args := append([]string{"show", "--property=ActiveState", "--value"}, units...)
		result, err := exec.CommandContext(ctx, "systemctl", args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("cannot check systemd agents: %w: %s", err, result)
		}
		for _, state := range strings.Fields(string(result)) {
			if state != "inactive" && state != "failed" {
				return fmt.Errorf("agents or scanner timers are still active; deboard them before using --agents")
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	_, dockerErr := exec.LookPath("docker")
	_, socketErr := os.Stat("/var/run/docker.sock")
	if dockerErr != nil && os.IsNotExist(socketErr) && os.Getenv("DOCKER_HOST") == "" && os.Getenv("DOCKER_CONTEXT") == "" {
		return nil
	}
	cli, err := onboard.CreateDockerClient()
	if err != nil {
		return fmt.Errorf("cannot check Docker agents before cleanup: %w", err)
	}
	defer cli.Close()
	containers, err := cli.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return fmt.Errorf("cannot check Docker agents before cleanup: %w", err)
	}
	known := onboard.GetKnownContainerMap()
	for _, container := range containers.Items {
		for _, name := range container.Names {
			name = strings.TrimPrefix(name, "/")
			_, agent := known[name]
			if agent || name == cm.RRA || name == cm.Imagescan {
				return fmt.Errorf("container %s still exists; deboard it before using --agents", name)
			}
		}
	}
	return nil
}
