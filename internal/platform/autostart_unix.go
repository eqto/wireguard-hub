//go:build !windows

package platform

// IsAutoStartEnabled reports whether WireguardHub is configured to start
// automatically. On Unix, autostart is handled via systemd services for
// individual WireGuard interfaces, not via the app itself. This always
// returns false.
func IsAutoStartEnabled() (bool, error) {
	return false, nil
}

// SetAutoStart is a no-op on Unix. Autostart is managed per-interface via
// systemd's wg-quick@<name> service (EnableService/DisableService).
func SetAutoStart(enabled bool) error {
	return nil
}
