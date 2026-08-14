//go:build !windows

package wireguard

import (
	"fmt"
	"path/filepath"
	"strings"

	"wireguardhub/internal/models"
	"wireguardhub/internal/server"
	"wireguardhub/internal/ssh"
)

// GetStatus retrieves the WireGuard status for the given server. On Unix,
// this uses `wg show all dump` for live stats and reads /etc/wireguard/*.conf
// for configured interfaces.
func (s *Service) GetStatus(serverID string) (models.WGStatus, error) {
	client, err := s.serverSvc.GetClient(serverID)
	if err != nil {
		return models.WGStatus{}, err
	}

	// Check if wg binary exists on the server.
	if !client.CommandExists("wg") {
		status := models.WGStatus{
			Interfaces:     []models.WGInterface{},
			WGNotInstalled: true,
		}
		s.fillServerInfo(serverID, client, &status)
		return status, nil
	}

	// Verify sudo access before running sudo commands.
	_, sudoStderr, sudoErr := client.ExecSilent("sudo true")
	if sudoErr != nil {
		msg := strings.TrimSpace(sudoStderr)
		if strings.Contains(msg, "incorrect password attempt") {
			return models.WGStatus{}, fmt.Errorf("Incorrect password")
		}
		return models.WGStatus{}, fmt.Errorf("sudo authentication failed: %s", msg)
	}

	// 1. Get running interface names and live stats from wg show all dump.
	runningStats := map[string]models.WGInterface{}
	stdout, _, _ := client.ExecSilent("sudo wg show all dump")
	if strings.TrimSpace(stdout) != "" {
		liveStatus := parseWGDump(stdout)
		for _, iface := range liveStatus.Interfaces {
			runningStats[iface.Name] = iface
		}
	}

	// 2. List all .conf files and parse each one.
	status := models.WGStatus{Interfaces: []models.WGInterface{}}
	// Populate server info (incl. HasSystemd) up front so we can decide
	// whether to query systemctl per interface below.
	s.fillServerInfo(serverID, client, &status)

	confListOut, _, _ := client.ExecSilent("sudo bash -c 'ls /etc/wireguard/*.conf 2>/dev/null'")
	for _, confPath := range strings.Split(strings.TrimSpace(confListOut), "\n") {
		confPath = strings.TrimSpace(confPath)
		if confPath == "" {
			continue
		}
		base := filepath.Base(confPath)
		ifaceName := strings.TrimSuffix(base, ".conf")

		confText, _, confErr := client.ExecSilentF("sudo cat %s", confPath)
		if confErr != nil {
			continue
		}

		iface := parseInterfaceConfig(confText, ifaceName)

		// 3. Determine online from wg dump.
		if live, ok := runningStats[ifaceName]; ok {
			iface.Online = true
			iface.PublicKey = live.PublicKey
			iface.RxBytes = live.RxBytes
			iface.TxBytes = live.TxBytes
			// Merge live peer stats (handshake, rx/tx) with config peer data.
			for j := range iface.Peers {
				for k := range live.Peers {
					if iface.Peers[j].PublicKey == live.Peers[k].PublicKey {
						iface.Peers[j].RxBytes = live.Peers[k].RxBytes
						iface.Peers[j].TxBytes = live.Peers[k].TxBytes
						iface.Peers[j].LatestHandshake = live.Peers[k].LatestHandshake
						if live.Peers[k].Endpoint != "" {
							iface.Peers[j].Endpoint = live.Peers[k].Endpoint
						}
						break
					}
				}
			}
		} else if iface.PrivateKey != "" {
			// Interface is offline: derive public key from the config file's private key.
			pubKey, _, err := client.ExecWithInputSilent("wg pubkey", iface.PrivateKey)
			if err == nil {
				iface.PublicKey = strings.TrimSpace(pubKey)
			}
		}

		// 4. Detect systemd service enabled state when systemd is available.
		if status.HasSystemd {
			iface.ServiceEnabled = isServiceEnabled(client, ifaceName)
		}

		status.Interfaces = append(status.Interfaces, iface)
	}

	return status, nil
}

// GetLocalInterfaceSummary returns a minimal list of the local machine's
// WireGuard interfaces (one per /etc/wireguard/*.conf) with their online
// state. It uses only silent execs so it does not emit terminal events —
// suitable for background polling to keep the system tray menu fresh.
func (s *Service) GetLocalInterfaceSummary() ([]models.TrayInterface, error) {
	client, err := s.serverSvc.GetClient(server.LocalServerID)
	if err != nil {
		return []models.TrayInterface{}, err
	}

	// If wg is not installed, there are no interfaces to show.
	if !client.CommandExists("wg") {
		return []models.TrayInterface{}, nil
	}

	// Running interface names from `wg show all dump`.
	running := map[string]bool{}
	stdout, _, _ := client.ExecSilent("sudo wg show all dump")
	if strings.TrimSpace(stdout) != "" {
		for _, line := range strings.Split(stdout, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.Split(line, "\t")
			if len(fields) > 0 && !strings.HasPrefix(fields[0], "peer") {
				running[fields[0]] = true
			}
		}
	}

	// Configured interfaces from /etc/wireguard/*.conf.
	confListOut, _, _ := client.ExecSilent("sudo bash -c 'ls /etc/wireguard/*.conf 2>/dev/null'")
	result := []models.TrayInterface{}
	for _, confPath := range strings.Split(strings.TrimSpace(confListOut), "\n") {
		confPath = strings.TrimSpace(confPath)
		if confPath == "" {
			continue
		}
		base := filepath.Base(confPath)
		ifaceName := strings.TrimSuffix(base, ".conf")
		result = append(result, models.TrayInterface{
			Name:   ifaceName,
			Online: running[ifaceName],
		})
	}
	return result, nil
}

// fillServerInfo populates hostname, OS, server IP, package manager, and
// systemd availability on the WGStatus. Results are cached per serverID.
func (s *Service) fillServerInfo(serverID string, client ssh.Executor, status *models.WGStatus) {
	s.serverInfoMu.Lock()
	cached, ok := s.serverInfoCache[serverID]
	s.serverInfoMu.Unlock()
	if ok {
		status.Hostname = cached.Hostname
		status.ServerIP = cached.ServerIP
		status.OS = cached.OS
		status.PackageManager = cached.PackageManager
		status.HasSystemd = cached.HasSystemd
		return
	}

	hostname, _, _ := client.Exec("hostname")
	status.Hostname = strings.TrimSpace(hostname)

	serverIP, _, _ := client.Exec("hostname -I | awk '{print $1}'")
	status.ServerIP = strings.TrimSpace(serverIP)

	osRelease, _, _ := client.Exec("cat /etc/os-release")
	for _, line := range strings.Split(osRelease, "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			status.OS = strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
			break
		}
	}

	status.PackageManager = detectPackageManager(client)

	status.HasSystemd = hasSystemd(client)

	s.serverInfoMu.Lock()
	s.serverInfoCache[serverID] = serverInfo{
		Hostname:       status.Hostname,
		ServerIP:       status.ServerIP,
		OS:             status.OS,
		PackageManager: status.PackageManager,
		HasSystemd:     status.HasSystemd,
	}
	s.serverInfoMu.Unlock()
}
