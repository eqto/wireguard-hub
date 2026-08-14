//go:build !windows

package platform

// IsElevated reports whether the current process is running with elevated
// privileges. On Unix, this always returns false — elevation is handled via
// sudo, not via the process token. The local client uses sudo password
// rewriting (see ssh.BaseExecutor) instead.
func IsElevated() bool {
	return false
}

// RelaunchAsAdmin is a no-op on Unix. Elevation is handled via sudo.
func RelaunchAsAdmin() error {
	return nil
}
