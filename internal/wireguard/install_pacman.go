//go:build !windows

package wireguard

import "wireguardhub/internal/ssh"

// installPacman installs WireGuard via pacman.
func (s *Service) installPacman(client ssh.Executor, emit func(string)) error {
	return s.runInstallStep(client, "sudo pacman -S --noconfirm wireguard-tools 2>&1", emit)
}
