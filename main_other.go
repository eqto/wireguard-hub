//go:build !windows

package main

// checkTunnelServiceArg is a no-op on non-Windows platforms. The tunnel
// service model (Windows SCM + WireGuardTunnel$<name> services) only exists
// on Windows.
func checkTunnelServiceArg() bool {
	return false
}
