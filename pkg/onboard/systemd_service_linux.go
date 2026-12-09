//go:build linux

package onboard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	dbus "github.com/coreos/go-systemd/v22/dbus"
	godbus "github.com/godbus/dbus/v5"
)

// PrintAgentRestartCounts reads counters without starting or resetting services.
func PrintAgentRestartCounts(ctx context.Context, out io.Writer, exclude map[string]bool) error {
	conn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to systemd: %w", err)
	}
	defer conn.Close()
	read := func(ctx context.Context, service string) (map[string]any, error) {
		properties, err := conn.GetAllPropertiesContext(ctx, service)
		if isSystemdUnitNotLoaded(err) {
			return nil, errRestartUnitNotLoaded
		}
		return properties, err
	}
	return printAgentRestartCounts(ctx, out, agentRestartServices(), exclude, read)
}

func isSystemdUnitNotLoaded(err error) bool {
	var dbusErr godbus.Error
	if errors.As(err, &dbusErr) {
		return dbusErr.Name == "org.freedesktop.systemd1.NoSuchUnit" || dbusErr.Name == "org.freedesktop.DBus.Error.UnknownObject"
	}
	return false
}

func GetSystemdServiceStatus(name string) (string, error) {
	ctx := context.Background()
	status := ""
	// Connect to systemd dbus
	conn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to connect to systemd: %v", err)
	}
	defer conn.Close()

	props, err := conn.GetUnitPropertiesContext(ctx, name)
	if err != nil {
		return "", fmt.Errorf("failed to get properties for service %s: %v", name, err)
	}
	status, ok := props["ActiveState"].(string)
	if !ok {
		return "", fmt.Errorf("could not interpret ActiveState for %s", name)
	}

	return status, nil
}

func ResetRestartCounter(service string) error {
	if service == "" {
		return nil
	}
	ctx := context.Background()

	dConn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to systemd: %v", err)
	}
	defer dConn.Close()

	return resetRestartCounter(ctx, service, dConn)
}

type restartCounterConnection interface {
	GetUnitPropertyContext(context.Context, string, string) (*dbus.Property, error)
	ResetFailedUnitContext(context.Context, string) error
	StartUnitContext(context.Context, string, string, chan<- string) (int, error)
}

func resetRestartCounter(ctx context.Context, service string, conn restartCounterConnection) error {
	loadState, err := conn.GetUnitPropertyContext(ctx, service, "LoadState")
	if isSystemdUnitNotLoaded(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("checking %s: %w", service, err)
	}
	if loadState.Value.Value() == "not-found" {
		return nil
	}
	if err := conn.ResetFailedUnitContext(ctx, service); err != nil {
		if isSystemdUnitNotLoaded(err) {
			return nil
		}
		return fmt.Errorf("failed to reset restart counter for %s: %w", service, err)
	}

	ch := make(chan string, 1)
	_, err = conn.StartUnitContext(ctx, service, "replace", ch)
	if err != nil {
		if isSystemdUnitNotLoaded(err) {
			return nil
		}
		return fmt.Errorf("failed to start %s: %w", service, err)
	}

	select {
	case msg := <-ch:
		if msg != "done" {
			return fmt.Errorf("failed to start %s: job result %q", service, msg)
		}
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(20 * time.Second):
		return fmt.Errorf("timeout waiting for %s to start", service)
	}

	return nil
}
