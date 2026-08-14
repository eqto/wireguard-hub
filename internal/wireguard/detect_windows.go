//go:build windows

package wireguard

import (
	"wireguardhub/internal/ssh"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.zx2c4.com/wireguard/windows/conf"
)

// detectPackageManager returns the package manager available on the host.
// On Windows, this is always "winget" (for the install flow). The WireGuard
// driver is auto-installed by CreateAdapter, so the package manager is only
// used as a fallback.
func detectPackageManager(client ssh.Executor) string {
	if client.CommandExists("winget") {
		return "winget"
	}
	return ""
}

// hasSystemd reports whether systemd is available. On Windows, this is
// always false — there is no systemd. The equivalent is the Windows Service
// Control Manager, which is always available.
func hasSystemd(client ssh.Executor) bool {
	return false
}

// isServiceEnabled reports whether the WireGuardTunnel$<iface> Windows
// service is configured for automatic startup. Returns true when the
// service's StartType is StartAutomatic.
func isServiceEnabled(client ssh.Executor, iface string) bool {
	serviceName, err := conf.ServiceNameOfTunnel(iface)
	if err != nil {
		return false
	}
	m, err := mgr.Connect()
	if err != nil {
		return false
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		return false
	}
	defer s.Close()
	config, err := s.Config()
	if err != nil {
		return false
	}
	return config.StartType == mgr.StartAutomatic
}

// isServiceRunning reports whether the WireGuardTunnel$<iface> Windows
// service is currently running.
func isServiceRunning(iface string) bool {
	serviceName, err := conf.ServiceNameOfTunnel(iface)
	if err != nil {
		return false
	}
	m, err := mgr.Connect()
	if err != nil {
		return false
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		return false
	}
	defer s.Close()
	status, err := s.Query()
	if err != nil {
		return false
	}
	return status.State == svc.Running
}
