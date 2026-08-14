//go:build windows

package wireguard

import (
	"fmt"
	"net"
	"os"
	"time"

	"wireguardhub/internal/models"
	"wireguardhub/internal/ssh"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/conf"
	"golang.zx2c4.com/wireguard/windows/driver"
)

// GetStatus retrieves the WireGuard status for the local machine. On Windows,
// this uses the WireGuardNT driver API (driver.OpenAdapter +
// adapter.Configuration) for live stats, and reads .conf files from the
// config directory for configured interfaces.
func (s *Service) GetStatus(serverID string) (models.WGStatus, error) {
	status := models.WGStatus{
		Interfaces: []models.WGInterface{},
		Platform:   "windows",
	}

	// Check if the WireGuardNT driver is loaded.
	_, driverErr := driver.RunningVersion()
	if driverErr != nil {
		// Driver not installed yet. Show WGNotInstalled so the UI can offer
		// the install flow (which creates the first adapter and auto-installs
		// the driver).
		status.WGNotInstalled = true
		s.fillServerInfo(serverID, nil, &status)
		return status, nil
	}

	// List configured tunnels from the config directory.
	configNames, err := conf.ListConfigNames()
	if err != nil {
		s.fillServerInfo(serverID, nil, &status)
		return status, nil
	}

	for _, name := range configNames {
		confPath := configPath(name)
		confText, err := os.ReadFile(confPath)
		if err != nil {
			// Try .conf.dpapi version (encrypted, used by official app)
			cfg, err2 := conf.LoadFromName(name)
			if err2 != nil {
				continue
			}
			iface := s.confToInterface(cfg, name, false)
			status.Interfaces = append(status.Interfaces, iface)
			continue
		}

		iface := parseInterfaceConfig(string(confText), name)

		// Check if the tunnel service is running and get live stats.
		if isServiceRunning(name) {
			iface.Online = true
			// Try to get live stats from the driver.
			adapter, err := driver.OpenAdapter(name)
			if err == nil {
				driverConf, err := adapter.Configuration()
				if err == nil {
					existingConf, _ := conf.FromWgQuick(string(confText), name)
					liveConf := conf.FromDriverConfiguration(driverConf, existingConf)
					if existingConf != nil {
						s.mergeLiveStats(&iface, liveConf)
					}
				}
				adapter.Close()
			}
		} else if iface.PrivateKey != "" {
			// Interface is offline: derive public key from the private key.
			pubKey := derivePublicKey(iface.PrivateKey)
			if pubKey != "" {
				iface.PublicKey = pubKey
			}
		}

		// Check if the tunnel service is set to auto-start.
		iface.ServiceEnabled = isServiceEnabled(nil, name)

		status.Interfaces = append(status.Interfaces, iface)
	}

	s.fillServerInfo(serverID, nil, &status)
	return status, nil
}

// confToInterface converts a conf.Config to a models.WGInterface.
func (s *Service) confToInterface(cfg *conf.Config, name string, online bool) models.WGInterface {
	iface := models.WGInterface{
		Name:       name,
		Online:     online,
		Peers:      []models.WGPeer{},
		PrivateKey: cfg.Interface.PrivateKey.String(),
		PublicKey:  cfg.Interface.PrivateKey.Public().String(),
	}
	if cfg.Interface.ListenPort > 0 {
		iface.ListenPort = int(cfg.Interface.ListenPort)
	}
	for _, p := range cfg.Peers {
		peer := models.WGPeer{
			PublicKey:  p.PublicKey.String(),
			Endpoint:   p.Endpoint.String(),
			AllowedIPs: []string{},
		}
		if !p.PresharedKey.IsZero() {
			peer.PresharedKey = p.PresharedKey.String()
		}
		if p.PersistentKeepalive > 0 {
			peer.PersistentKeepalive = int(p.PersistentKeepalive)
		}
		for _, aip := range p.AllowedIPs {
			peer.AllowedIPs = append(peer.AllowedIPs, aip.String())
		}
		iface.Peers = append(iface.Peers, peer)
	}
	return iface
}

// mergeLiveStats merges live peer stats (rx/tx, handshake, endpoint) from
// the driver configuration into the interface.
func (s *Service) mergeLiveStats(iface *models.WGInterface, liveConf *conf.Config) {
	for j := range iface.Peers {
		for k := range liveConf.Peers {
			if iface.Peers[j].PublicKey == liveConf.Peers[k].PublicKey.String() {
				iface.Peers[j].RxBytes = int64(liveConf.Peers[k].RxBytes)
				iface.Peers[j].TxBytes = int64(liveConf.Peers[k].TxBytes)
				if !liveConf.Peers[k].LastHandshakeTime.IsEmpty() {
					iface.Peers[j].LatestHandshake = time.Unix(0, 0).Add(time.Duration(liveConf.Peers[k].LastHandshakeTime))
				}
				if !liveConf.Peers[k].Endpoint.IsEmpty() {
					iface.Peers[j].Endpoint = liveConf.Peers[k].Endpoint.String()
				}
				break
			}
		}
	}
}

// derivePublicKey computes the WireGuard public key from a base64-encoded
// private key using curve25519. This avoids needing the `wg pubkey` command.
func derivePublicKey(base64PrivKey string) string {
	key, err := conf.NewPrivateKeyFromString(base64PrivKey)
	if err != nil {
		return ""
	}
	return key.Public().String()
}

// GetLocalInterfaceSummary returns a minimal list of the local machine's
// WireGuard interfaces with their online state. Uses the Windows service
// manager — no shell commands needed.
func (s *Service) GetLocalInterfaceSummary() ([]models.TrayInterface, error) {
	configNames, err := conf.ListConfigNames()
	if err != nil {
		return []models.TrayInterface{}, nil
	}

	result := []models.TrayInterface{}
	for _, name := range configNames {
		result = append(result, models.TrayInterface{
			Name:   name,
			Online: isServiceRunning(name),
		})
	}
	return result, nil
}

// fillServerInfo populates hostname, OS, server IP on the WGStatus for
// Windows. On Windows, there is no package manager or systemd. Hostname and
// OS version are obtained via Windows APIs (no shell commands needed).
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

	// Hostname
	host, err := windows.ComputerName()
	if err == nil {
		status.Hostname = host
	}

	// OS version
	status.OS = getWindowsVersion()

	// Server IP — get the first non-loopback IPv4 address.
	status.ServerIP = getLocalIP()

	// No package manager or systemd on Windows.
	status.PackageManager = ""
	status.HasSystemd = false

	s.serverInfoMu.Lock()
	s.serverInfoCache[serverID] = serverInfo{
		Hostname:   status.Hostname,
		ServerIP:   status.ServerIP,
		OS:         status.OS,
		HasSystemd: false,
	}
	s.serverInfoMu.Unlock()
}

// getWindowsVersion returns a human-readable Windows version string.
func getWindowsVersion() string {
	info := windows.RtlGetVersion()
	if info == nil {
		return "Windows"
	}
	major := info.MajorVersion
	minor := info.MinorVersion
	build := info.BuildNumber

	var name string
	switch {
	case major == 10 && build >= 22000:
		name = "Windows 11"
	case major == 10:
		name = "Windows 10"
	case major == 6 && minor == 3:
		name = "Windows 8.1"
	case major == 6 && minor == 2:
		name = "Windows 8"
	default:
		name = fmt.Sprintf("Windows %d.%d", major, minor)
	}
	return fmt.Sprintf("%s (build %d)", name, build)
}

// getLocalIP returns the first non-loopback IPv4 address of the local machine.
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ip4 := ipNet.IP.To4(); ip4 != nil {
				return ip4.String()
			}
		}
	}
	return ""
}
