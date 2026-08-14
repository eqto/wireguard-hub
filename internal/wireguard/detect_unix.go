//go:build !windows

package wireguard

import (
	"strings"

	"wireguardhub/internal/ssh"
)

// detectPackageManager probes the host for a supported package manager and
// returns its short name ("apt", "dnf", "yum", "pacman") or "" if none is
// found.
func detectPackageManager(client ssh.Executor) string {
	switch {
	case client.CommandExists("apt-get"):
		return "apt"
	case client.CommandExists("dnf"):
		return "dnf"
	case client.CommandExists("yum"):
		return "yum"
	case client.CommandExists("pacman"):
		return "pacman"
	}
	return ""
}

// hasSystemd reports whether the host is booted with systemd and has
// systemctl available. Used to decide whether wg-quick@<iface> service
// management is possible.
func hasSystemd(client ssh.Executor) bool {
	if !client.CommandExists("systemctl") {
		return false
	}
	if _, _, err := client.ExecSilent("test -d /run/systemd/system"); err != nil {
		return false
	}
	return true
}

// isServiceEnabled reports whether wg-quick@<iface> is enabled in systemd.
// Only returns true when `systemctl is-enabled` prints exactly "enabled".
func isServiceEnabled(client ssh.Executor, iface string) bool {
	out, _, err := client.ExecSilentF("systemctl is-enabled wg-quick@%s 2>/dev/null", iface)
	if err != nil {
		return false
	}
	return strings.TrimSpace(out) == "enabled"
}
