//go:build windows

package platform

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

const autostartKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const autostartValue = "WireguardHub"

// IsAutoStartEnabled reports whether WireguardHub is configured to start
// automatically when the user logs in to Windows (via the HKCU Run key).
func IsAutoStartEnabled() (bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, autostartKey, registry.QUERY_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return false, nil
		}
		return false, err
	}
	defer k.Close()

	_, _, err = k.GetStringValue(autostartValue)
	if err != nil {
		if err == registry.ErrNotExist {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// SetAutoStart enables or disables WireguardHub starting automatically when
// the user logs in to Windows. When enabled, it writes the executable path
// to the HKCU\Software\Microsoft\Windows\CurrentVersion\Run\WireguardHub
// registry value. When disabled, it removes the value.
func SetAutoStart(enabled bool) error {
	if !enabled {
		k, err := registry.OpenKey(registry.CURRENT_USER, autostartKey, registry.SET_VALUE)
		if err != nil {
			if err == registry.ErrNotExist {
				return nil
			}
			return err
		}
		defer k.Close()
		return k.DeleteValue(autostartValue)
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, autostartKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("failed to open autostart registry key: %w", err)
	}
	defer k.Close()

	return k.SetStringValue(autostartValue, exe)
}
