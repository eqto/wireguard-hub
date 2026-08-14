//go:build windows

package wireguard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"wireguardhub/internal/models"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.zx2c4.com/wireguard/windows/conf"
)

// GenerateKeyPair generates a new WireGuard key pair using the conf
// package's curve25519 implementation. No shell commands needed.
func (s *Service) GenerateKeyPair(serverID string) (models.KeyPair, error) {
	privKey, err := conf.NewPrivateKey()
	if err != nil {
		return models.KeyPair{}, fmt.Errorf("failed to generate private key: %w", err)
	}
	return models.KeyPair{
		PublicKey:  privKey.Public().String(),
		PrivateKey: privKey.String(),
	}, nil
}

// CreateInterface creates a new WireGuard tunnel on Windows. It writes the
// .conf file to the config directory, installs and starts the
// WireGuardTunnel$<name> Windows service (which runs our exe with
// /tunnelservice <confpath>).
func (s *Service) CreateInterface(req models.CreateInterfaceRequest) (models.WGInterface, error) {
	privKey := req.PrivateKey
	if privKey == "" {
		kp, err := s.GenerateKeyPair(req.ServerID)
		if err != nil {
			return models.WGInterface{}, err
		}
		privKey = kp.PrivateKey
	}

	key, err := conf.NewPrivateKeyFromString(privKey)
	if err != nil {
		return models.WGInterface{}, fmt.Errorf("invalid private key: %w", err)
	}
	pubKey := key.Public().String()

	address := req.Address
	if address == "" {
		address = "10.0.0.1/24"
	}

	// Build the wg-quick config text.
	var confText strings.Builder
	confText.WriteString("[Interface]\n")
	confText.WriteString(fmt.Sprintf("PrivateKey = %s\n", privKey))
	confText.WriteString(fmt.Sprintf("Address = %s\n", address))
	if req.ListenPort > 0 {
		confText.WriteString(fmt.Sprintf("ListenPort = %d\n", req.ListenPort))
	}
	if req.Endpoint != "" {
		confText.WriteString(fmt.Sprintf("Endpoint = %s\n", req.Endpoint))
	}
	confText.WriteString("\n")

	// Validate the tunnel name.
	if !conf.TunnelNameIsValid(req.Name) {
		return models.WGInterface{}, fmt.Errorf("invalid tunnel name: %s", req.Name)
	}

	// Write the .conf file to the config directory.
	confDir := configDir()
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		return models.WGInterface{}, fmt.Errorf("failed to create config directory: %w", err)
	}
	confPath := filepath.Join(confDir, req.Name+".conf")
	if err := os.WriteFile(confPath, []byte(confText.String()), 0o600); err != nil {
		return models.WGInterface{}, fmt.Errorf("failed to write config file: %w", err)
	}

	// Install and start the tunnel service. The service runs our exe with
	// /tunnelservice <confpath>, which calls tunnel.Run() to create the
	// adapter and configure it.
	serviceEnabled := req.EnableService
	if err := installTunnelService(confPath, serviceEnabled); err != nil {
		// If service installation fails, remove the config file so we don't
		// leave a stale config.
		_ = os.Remove(confPath)
		return models.WGInterface{}, fmt.Errorf("failed to install tunnel service: %w", err)
	}

	return models.WGInterface{
		Name:           req.Name,
		PublicKey:      pubKey,
		PrivateKey:     privKey,
		ListenPort:     req.ListenPort,
		Endpoint:       req.Endpoint,
		Peers:          []models.WGPeer{},
		ServiceEnabled: serviceEnabled,
	}, nil
}

// installTunnelService creates and starts the WireGuardTunnel$<name> Windows
// service. If autoStart is true, the service is set to StartAutomatic;
// otherwise it's StartManual (started now but won't auto-start on boot).
func installTunnelService(confPath string, autoStart bool) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to service manager: %w", err)
	}
	defer m.Disconnect()

	name, err := conf.NameFromPath(confPath)
	if err != nil {
		return err
	}
	serviceName, err := conf.ServiceNameOfTunnel(name)
	if err != nil {
		return err
	}

	// If the service already exists, delete it first (matching the official
	// WireGuard app's behavior).
	existing, err := m.OpenService(serviceName)
	if err == nil {
		existing.Close()
		if err := uninstallTunnelService(name); err != nil {
			return fmt.Errorf("failed to remove existing service: %w", err)
		}
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	startType := uint32(mgr.StartManual)
	if autoStart {
		startType = mgr.StartAutomatic
	}

	config := mgr.Config{
		ServiceType:  windows.SERVICE_WIN32_OWN_PROCESS,
		StartType:    startType,
		ErrorControl: mgr.ErrorNormal,
		Dependencies: []string{"Nsi", "TcpIp"},
		DisplayName:  "WireGuard Tunnel: " + name,
		SidType:      windows.SERVICE_SID_TYPE_UNRESTRICTED,
	}

	svcHandle, err := m.CreateService(serviceName, exePath, config, "/tunnelservice", confPath)
	if err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}
	defer svcHandle.Close()

	return svcHandle.Start()
}

// uninstallTunnelService stops and deletes the WireGuardTunnel$<name> service.
func uninstallTunnelService(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	serviceName, err := conf.ServiceNameOfTunnel(name)
	if err != nil {
		return err
	}

	s, err := m.OpenService(serviceName)
	if err != nil {
		return nil // Already gone
	}
	defer s.Close()

	_, _ = s.Control(svc.Stop)
	return s.Delete()
}

// EnableService sets the WireGuardTunnel$<name> service to auto-start on boot.
func (s *Service) EnableService(serverID string, name string) (bool, error) {
	return setServiceStartType(name, mgr.StartAutomatic)
}

// DisableService sets the WireGuardTunnel$<name> service to manual start
// (won't auto-start on boot, but can still be started manually).
func (s *Service) DisableService(serverID string, name string) (bool, error) {
	return setServiceStartType(name, mgr.StartManual)
}

// setServiceStartType updates the StartType of the tunnel service.
func setServiceStartType(name string, startType uint32) (bool, error) {
	m, err := mgr.Connect()
	if err != nil {
		return false, err
	}
	defer m.Disconnect()

	serviceName, err := conf.ServiceNameOfTunnel(name)
	if err != nil {
		return false, err
	}

	s, err := m.OpenService(serviceName)
	if err != nil {
		return false, fmt.Errorf("tunnel service not found: %w", err)
	}
	defer s.Close()

	config, err := s.Config()
	if err != nil {
		return false, err
	}
	config.StartType = startType
	if err := s.UpdateConfig(config); err != nil {
		return false, err
	}
	return true, nil
}

// BringUpInterface starts the WireGuardTunnel$<name> Windows service, which
// brings up the tunnel adapter.
func (s *Service) BringUpInterface(serverID string, name string) (bool, error) {
	if err := startTunnelService(name); err != nil {
		return false, fmt.Errorf("failed to bring up interface: %w", err)
	}
	return true, nil
}

// BringDownInterface stops the WireGuardTunnel$<name> Windows service, which
// tears down the tunnel adapter.
func (s *Service) BringDownInterface(serverID string, name string) (bool, error) {
	if err := stopTunnelService(name); err != nil {
		return false, fmt.Errorf("failed to bring down interface: %w", err)
	}
	return true, nil
}

// RestartInterface stops and starts the tunnel service.
func (s *Service) RestartInterface(serverID string, name string) (bool, error) {
	_ = stopTunnelService(name) // ignore errors if already stopped
	if err := startTunnelService(name); err != nil {
		return false, fmt.Errorf("failed to restart interface: %w", err)
	}
	return true, nil
}

// startTunnelService starts the WireGuardTunnel$<name> service.
func startTunnelService(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	serviceName, err := conf.ServiceNameOfTunnel(name)
	if err != nil {
		return err
	}

	s, err := m.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("tunnel service not found: %w", err)
	}
	defer s.Close()

	return s.Start()
}

// stopTunnelService stops the WireGuardTunnel$<name> service.
func stopTunnelService(name string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	serviceName, err := conf.ServiceNameOfTunnel(name)
	if err != nil {
		return err
	}

	s, err := m.OpenService(serviceName)
	if err != nil {
		return nil // Already gone
	}
	defer s.Close()

	_, err = s.Control(svc.Stop)
	return err
}

// windowsImport is used to prevent unused import warnings.
var _ = windows.SERVICE_WIN32_OWN_PROCESS

// DeleteInterface stops and removes the tunnel service, then deletes the
// .conf file.
func (s *Service) DeleteInterface(serverID string, name string) (bool, error) {
	if err := uninstallTunnelService(name); err != nil {
		return false, fmt.Errorf("failed to uninstall tunnel service: %w", err)
	}

	confPath := configPath(name)
	if err := os.Remove(confPath); err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("failed to remove config file: %w", err)
	}

	return true, nil
}

// GetInterfaceConfig reads the .conf file for the given interface.
func (s *Service) GetInterfaceConfig(serverID string, name string) (string, error) {
	confPath := configPath(name)
	data, err := os.ReadFile(confPath)
	if err != nil {
		// Try the encrypted .conf.dpapi version (used by official app)
		cfg, err2 := conf.LoadFromName(name)
		if err2 != nil {
			return "", fmt.Errorf("failed to read config: %w", err)
		}
		return cfg.ToWgQuick(), nil
	}
	return string(data), nil
}

// SyncConfig reconfigures the running tunnel adapter with the current .conf
// file contents. On Windows, this stops and restarts the tunnel service
// (which re-reads the config file on startup). A hot-reload via
// adapter.SetConfiguration is possible but complex; the restart approach is
// simpler and matches the official WireGuard app's behavior for config edits.
func (s *Service) SyncConfig(serverID string, name string) (bool, error) {
	_ = stopTunnelService(name)
	if err := startTunnelService(name); err != nil {
		return false, fmt.Errorf("failed to sync config: %w", err)
	}
	return true, nil
}

// windowsImport is used to prevent unused import warnings.
var _ = exec.Command
