package deboard

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestPermissionGuidance(t *testing.T) {
	permission := &os.PathError{Op: "lstat", Path: "/protected/scanner", Err: os.ErrPermission}
	other := errors.New("Docker unavailable")
	joined := errors.Join(other, permission)
	got := withPermissionGuidance(joined, "retry as administrator")
	if !errors.Is(got, os.ErrPermission) || !errors.Is(got, other) {
		t.Fatalf("guidance lost original errors: %v", got)
	}
	if !strings.Contains(got.Error(), "Action: retry as administrator") {
		t.Fatalf("missing guidance: %v", got)
	}
	if withPermissionGuidance(other, "unused") != other || withPermissionGuidance(nil, "unused") != nil {
		t.Fatal("guidance changed a non-permission result")
	}
}

func TestAppArmorPermissionMessage(t *testing.T) {
	permission := &os.PathError{Op: "open", Path: "/sys/kernel/security/apparmor/profiles", Err: os.ErrPermission}
	err := appArmorCleanupError(permission)
	if !errors.Is(err, os.ErrPermission) || !errors.Is(err, permission) {
		t.Fatalf("lost original permission error: %v", err)
	}
	if !strings.Contains(err.Error(), "permission denied") || !strings.Contains(err.Error(), "sudo knoxctl vm cleanup --apparmor-profile") {
		t.Fatalf("missing actionable command: %v", err)
	}
	if strings.Contains(err.Error(), permission.Path) {
		t.Fatalf("raw path still displayed: %v", err)
	}
	other := errors.New("KubeArmor is still running")
	if appArmorCleanupError(other) != other || appArmorCleanupError(nil) != nil {
		t.Fatal("non-permission result changed")
	}
}

func TestScannerPermissionFailureDoesNotPreventOtherRemovals(t *testing.T) {
	var output bytes.Buffer
	removed := false
	err := uninstallScanners([]scannerUninstaller{
		{"VM scanner", func() error {
			return &os.PathError{Op: "lstat", Path: "/var/lib/knoxctl/vm-scan", Err: os.ErrPermission}
		}},
		{"RRA", func() error { return os.ErrNotExist }},
		{"image scanner", func() error { removed = true; return nil }},
	}, &output)
	if !errors.Is(err, os.ErrPermission) || !removed {
		t.Fatalf("expected permission failure and remaining cleanup, got %v (removed=%v)", err, removed)
	}
	for _, want := range []string{"--vm-scanner", "--disbale-vmscan=false", "scanners may continue running"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
	for _, want := range []string{"Failed to remove VM scanner.", "RRA is not installed; skipping.", "image scanner removed successfully."} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("missing %q in output %q", want, output.String())
		}
	}
}
