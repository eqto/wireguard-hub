//go:build windows

package wireguard

import (
	"fmt"
	"os"
	"strings"

	"wireguardhub/internal/models"

	"golang.zx2c4.com/wireguard/windows/conf"
)

// AddPeer adds a peer to a WireGuard tunnel on Windows. It reads the .conf
// file, appends a [Peer] section, writes it back, and restarts the tunnel
// service to apply the change.
func (s *Service) AddPeer(req models.AddPeerRequest) (models.AddPeerResult, error) {
	confPath := configPath(req.Interface)
	confText, err := os.ReadFile(confPath)
	if err != nil {
		// Try encrypted version
		cfg, err2 := conf.LoadFromName(req.Interface)
		if err2 != nil {
			return models.AddPeerResult{}, fmt.Errorf("failed to read config: %w", err)
		}
		confText = []byte(cfg.ToWgQuick())
	}

	// Check if this is a client interface (no ListenPort in config).
	isClientInterface := !configHasListenPort(string(confText))
	if isClientInterface {
		if req.Endpoint == "" {
			return models.AddPeerResult{}, fmt.Errorf("client interface requires peer endpoint")
		}
		// Check for existing peers
		cfg := parseWGConfig(string(confText))
		if len(cfg.peers) > 0 {
			return models.AddPeerResult{}, fmt.Errorf("client interface can only have one server peer")
		}
	}

	pubKey := req.PublicKey
	var privKey string

	if pubKey == "" {
		kp, err := s.GenerateKeyPair(req.ServerID)
		if err != nil {
			return models.AddPeerResult{}, err
		}
		pubKey = kp.PublicKey
		privKey = kp.PrivateKey
	}

	// Append the [Peer] section to the config text.
	peerSection := buildPeerSection(req, pubKey)
	updatedConf := strings.TrimRight(string(confText), "\n") + "\n" + peerSection

	if err := os.WriteFile(confPath, []byte(updatedConf), 0o600); err != nil {
		return models.AddPeerResult{}, fmt.Errorf("failed to write config file: %w", err)
	}

	// Restart the tunnel service to apply the change.
	s.SyncConfig(req.ServerID, req.Interface)

	clientConfig := generateClientConfig(privKey, pubKey, req)

	return models.AddPeerResult{
		PublicKey: pubKey,
		Config:    clientConfig,
	}, nil
}

// RemovePeer removes a peer from a WireGuard tunnel on Windows. It reads the
// .conf file, removes the matching [Peer] section, writes it back, and
// restarts the tunnel service.
func (s *Service) RemovePeer(serverID string, iface string, publicKey string) (bool, error) {
	confPath := configPath(iface)
	confText, err := os.ReadFile(confPath)
	if err != nil {
		return false, fmt.Errorf("failed to read config: %w", err)
	}

	updatedConf := removePeerSection(string(confText), publicKey)
	if err := os.WriteFile(confPath, []byte(updatedConf), 0o600); err != nil {
		return false, fmt.Errorf("failed to write config file: %w", err)
	}

	// Restart the tunnel service to apply the change.
	s.SyncConfig(serverID, iface)

	return true, nil
}

// UpdatePeerMeta updates a peer's metadata (name, description, endpoint,
// allowed IPs, public key) in the .conf file and optionally restarts the
// tunnel service.
func (s *Service) UpdatePeerMeta(req models.UpdatePeerMetaRequest) (bool, error) {
	confPath := configPath(req.Interface)
	confText, err := os.ReadFile(confPath)
	if err != nil {
		return false, fmt.Errorf("failed to read config: %w", err)
	}

	updatedConf := updatePeerMetaInConfig(string(confText), req.PublicKey, req.Name, req.Description)
	if updatedConf == "" {
		return false, fmt.Errorf("peer not found in config: %s", req.PublicKey)
	}

	// Also update Endpoint and AllowedIPs in the config file if provided.
	if req.Endpoint != "" {
		updatedConf = updatePeerFieldInConfig(updatedConf, req.PublicKey, "Endpoint", req.Endpoint)
	}
	if len(req.AllowedIPs) > 0 {
		updatedConf = updatePeerFieldInConfig(updatedConf, req.PublicKey, "AllowedIPs", strings.Join(req.AllowedIPs, ","))
	}

	if req.NewPublicKey != "" && req.NewPublicKey != req.PublicKey {
		updatedConf = updatePeerFieldInConfig(updatedConf, req.PublicKey, "PublicKey", req.NewPublicKey)
	}

	if err := os.WriteFile(confPath, []byte(updatedConf), 0o600); err != nil {
		return false, fmt.Errorf("failed to write config: %w", err)
	}

	// If restart requested, restart the tunnel service to apply changes.
	if req.Restart {
		s.SyncConfig(req.ServerID, req.Interface)
	}

	return true, nil
}
