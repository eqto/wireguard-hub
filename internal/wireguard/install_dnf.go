//go:build !windows

package wireguard

import "wireguardhub/internal/ssh"

// installDnf installs WireGuard via dnf.
func (s *Service) installDnf(client ssh.Executor, emit func(string)) error {
	return s.runInstallStep(client, "sudo dnf install -y wireguard-tools 2>&1", emit)
}
