//go:build !windows

package wireguard

import "wireguardhub/internal/ssh"

// installYum installs WireGuard via yum, enabling epel-release first since
// wireguard-tools lives in EPEL on yum-based distros (CentOS, Amazon Linux).
// Both commands are chained inside a single `sudo bash -c` so the sudo
// password (fed via stdin with -S) is only needed once.
func (s *Service) installYum(client ssh.Executor, emit func(string)) error {
	return s.runInstallStep(client, "sudo bash -c 'yum install -y epel-release 2>&1 && yum install -y wireguard-tools 2>&1'", emit)
}
