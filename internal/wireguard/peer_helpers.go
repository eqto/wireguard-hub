package wireguard

import (
	"fmt"
	"strings"

	"wireguardhub/internal/models"
)

// buildPeerSection builds the [Peer] section text for a new peer.
func buildPeerSection(req models.AddPeerRequest, pubKey string) string {
	var peerSection strings.Builder
	peerSection.WriteString("\n[Peer]\n")
	peerSection.WriteString(fmt.Sprintf("PublicKey = %s\n", pubKey))
	if req.Name != "" {
		peerSection.WriteString(fmt.Sprintf("# Name = %s\n", req.Name))
	}
	if req.Description != "" {
		peerSection.WriteString(fmt.Sprintf("# Description = %s\n", req.Description))
	}
	peerSection.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(req.AllowedIPs, ",")))
	if req.PresharedKey != "" {
		peerSection.WriteString(fmt.Sprintf("PresharedKey = %s\n", req.PresharedKey))
	}
	if req.Endpoint != "" {
		peerSection.WriteString(fmt.Sprintf("Endpoint = %s\n", req.Endpoint))
	}
	if req.PersistentKeepalive > 0 {
		peerSection.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", req.PersistentKeepalive))
	}
	return peerSection.String()
}

// generateClientConfig generates a client config from the given private key,
// public key, and request. Used when adding a peer to a server interface
// (the peer gets a downloadable client config).
func generateClientConfig(privKey string, pubKey string, req models.AddPeerRequest) string {
	var conf strings.Builder
	conf.WriteString("[Interface]\n")
	if privKey != "" {
		conf.WriteString(fmt.Sprintf("PrivateKey = %s\n", privKey))
	}
	if len(req.AllowedIPs) > 0 {
		conf.WriteString(fmt.Sprintf("Address = %s\n", req.AllowedIPs[0]))
	}
	conf.WriteString("\n[Peer]\n")
	conf.WriteString(fmt.Sprintf("PublicKey = %s\n", pubKey))
	if len(req.AllowedIPs) > 0 {
		conf.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(req.AllowedIPs, ", ")))
	}
	if req.Endpoint != "" {
		conf.WriteString(fmt.Sprintf("Endpoint = %s\n", req.Endpoint))
	}
	if req.PersistentKeepalive > 0 {
		conf.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", req.PersistentKeepalive))
	}
	return conf.String()
}

// removePeerSection removes the [Peer] section matching the given public key from the config text.
func removePeerSection(configText string, publicKey string) string {
	cfg := parseWGConfig(configText)
	cfg.removePeer(publicKey)
	return cfg.serialize()
}

// updatePeerFieldInConfig updates a field (e.g. Endpoint, AllowedIPs) in the [Peer] section
// matching the given public key. Returns the original text if peer not found.
func updatePeerFieldInConfig(configText string, publicKey string, field string, value string) string {
	cfg := parseWGConfig(configText)
	peer := cfg.findPeer(publicKey)
	if peer == nil {
		return configText
	}
	peer.set(field, value)
	return cfg.serialize()
}

// updatePeerMetaInConfig adds or updates # Name and # Description comments in the
// [Peer] section matching the given public key. Returns empty string if peer not found.
func updatePeerMetaInConfig(configText string, publicKey string, name string, description string) string {
	cfg := parseWGConfig(configText)
	peer := cfg.findPeer(publicKey)
	if peer == nil {
		return ""
	}
	peer.setMetadata(name, description)
	return cfg.serialize()
}
