//go:build windows

package main

import (
	"log"
	"os"

	"golang.zx2c4.com/wireguard/windows/tunnel"
)

// runTunnelService runs the WireGuard tunnel service for the given config
// path. This is invoked when the exe is started with /tunnelservice <confpath>,
// matching the pattern used by the official WireGuard Windows app's
// embeddable-dll-service. The Windows SCM (Service Control Manager) calls
// this when starting a WireGuardTunnel$<name> service.
//
// We do NOT call conf.PresetRootDirectory() — we use the default path
// (C:\Program Files\WireGuard\Data\Configurations\) so we interoperate
// with the official WireGuard app.
func runTunnelService(confPath string) {
	tunnel.UseFixedGUIDInsteadOfDeterministic = true
	if err := tunnel.Run(confPath); err != nil {
		log.Fatalf("Tunnel service error: %v", err)
	}
}

// checkTunnelServiceArg checks if the process was started as a tunnel service
// (via /tunnelservice <confpath>). If so, it runs the tunnel service and
// returns true. The caller should exit immediately when this returns true.
func checkTunnelServiceArg() bool {
	if len(os.Args) >= 3 && os.Args[1] == "/tunnelservice" {
		runTunnelService(os.Args[2])
		return true
	}
	return false
}
