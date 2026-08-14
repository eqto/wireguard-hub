package wireguard

import (
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"wireguardhub/internal/models"
	"wireguardhub/internal/server"
)

type Service struct {
	serverSvc *server.Service
	mu        sync.Mutex
	session   io.Closer

	serverInfoMu    sync.Mutex
	serverInfoCache map[string]serverInfo
}

type serverInfo struct {
	Hostname       string
	ServerIP       string
	OS             string
	PackageManager string
	HasSystemd     bool
}

func NewService(serverSvc *server.Service) *Service {
	return &Service{serverSvc: serverSvc, serverInfoCache: make(map[string]serverInfo)}
}

func parseWGDump(output string) models.WGStatus {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	status := models.WGStatus{Interfaces: []models.WGInterface{}}

	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		return status
	}

	ifaceMap := make(map[string]*models.WGInterface)
	var ifaceOrder []string

	for _, line := range lines {
		fields := strings.Split(line, "\t")

		// Interface line: interface, private-key, public-key, listen-port, fwmark (5 fields).
		// Peer line: interface, public-key, preshared-key, endpoint, allowed-ips,
		//            latest-handshake, transfer-rx, transfer-tx, persistent-keepalive (9 fields).
		if len(fields) <= 5 {
			ifaceName := fields[0]
			if _, ok := ifaceMap[ifaceName]; !ok {
				ifaceMap[ifaceName] = &models.WGInterface{
					Name:  ifaceName,
					Peers: []models.WGPeer{},
				}
				ifaceOrder = append(ifaceOrder, ifaceName)
			}
			iface := ifaceMap[ifaceName]
			iface.PrivateKey = fields[1]
			iface.PublicKey = fields[2]
			iface.ListenPort, _ = strconv.Atoi(fields[3])
			// fields[4] is fwmark (unused)
			continue
		}

		if len(fields) >= 8 {
			ifaceName := fields[0]
			iface, ok := ifaceMap[ifaceName]
			if !ok {
				continue
			}

			peer := models.WGPeer{
				PublicKey:    fields[1],
				PresharedKey: fields[2],
				Endpoint:     fields[3],
				AllowedIPs:   []string{},
			}
			if peer.Endpoint == "(none)" {
				peer.Endpoint = ""
			}

			allowedIPs := strings.Split(fields[4], ",")
			for _, ip := range allowedIPs {
				ip = strings.TrimSpace(ip)
				if ip != "" {
					peer.AllowedIPs = append(peer.AllowedIPs, ip)
				}
			}

			if fields[5] != "(none)" && fields[5] != "" {
				peer.LatestHandshake = parseTimestamp(fields[5])
			}

			peer.RxBytes, _ = strconv.ParseInt(fields[6], 10, 64)
			peer.TxBytes, _ = strconv.ParseInt(fields[7], 10, 64)

			if len(fields) > 8 {
				peer.PersistentKeepalive, _ = strconv.Atoi(fields[8])
			}

			iface.Peers = append(iface.Peers, peer)
			iface.RxBytes += peer.RxBytes
			iface.TxBytes += peer.TxBytes
		}
	}

	for _, name := range ifaceOrder {
		status.Interfaces = append(status.Interfaces, *ifaceMap[name])
	}

	return status
}

func configHasListenPort(configText string) bool {
	cfg := parseWGConfig(configText)
	return cfg.interfaceSection != nil && cfg.interfaceSection.get("listenport") != ""
}

func parseInterfaceConfig(configText, ifaceName string) models.WGInterface {
	cfg := parseWGConfig(configText)
	iface := models.WGInterface{
		Name:   ifaceName,
		Online: false,
		Peers:  []models.WGPeer{},
	}

	if cfg.interfaceSection != nil {
		for _, l := range cfg.interfaceSection.lines {
			if !l.isKV {
				continue
			}
			switch l.key {
			case "privatekey":
				iface.PrivateKey = l.value
			case "listenport":
				iface.ListenPort, _ = strconv.Atoi(l.value)
			case "endpoint":
				iface.Endpoint = l.value
			}
		}
	}

	for _, p := range cfg.peers {
		peer := models.WGPeer{AllowedIPs: []string{}}
		for _, l := range p.lines {
			if !l.isKV {
				continue
			}
			switch l.key {
			case "publickey":
				peer.PublicKey = l.value
			case "endpoint":
				peer.Endpoint = l.value
			case "allowedips":
				for _, ip := range strings.Split(l.value, ",") {
					ip = strings.TrimSpace(ip)
					if ip != "" {
						peer.AllowedIPs = append(peer.AllowedIPs, ip)
					}
				}
			case "presharedkey":
				peer.PresharedKey = l.value
			case "persistentkeepalive":
				peer.PersistentKeepalive, _ = strconv.Atoi(l.value)
			case "# name":
				peer.Name = l.value
			case "# description":
				peer.Description = l.value
			}
		}
		iface.Peers = append(iface.Peers, peer)
	}

	return iface
}

func parseTimestamp(s string) time.Time {
	ts, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(ts, 0)
}
