//go:build windows

package wireguard

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.zx2c4.com/wireguard/windows/driver"
)

// InstallWireGuard on Windows verifies that the WireGuardNT driver is
// available. Unlike Unix, where WireGuard userspace tools (wg, wg-quick)
// must be installed via a package manager, the WireGuardNT driver is
// embedded in the WireguardHub executable (as an RT_RCDATA resource) and is
// auto-installed when the first tunnel adapter is created via
// driver.CreateAdapter. So this function just checks if the driver is
// already loaded and emits progress events.
func (s *Service) InstallWireGuard(serverID string) (bool, error) {
	emit := func(line string) {
		application.Get().Event.Emit("ssh-terminal", map[string]interface{}{
			"serverId": serverID,
			"kind":     "output",
			"line":     line,
		})
	}

	emit("Checking WireGuardNT driver status...")
	_, err := driver.RunningVersion()
	if err == nil {
		version := driver.Version()
		emit(fmt.Sprintf("WireGuardNT driver %s is already installed.", version))
		emitInstallDone(true, "")
		return true, nil
	}

	// Driver not loaded yet. It will be auto-installed when the first tunnel
	// is created. Emit a message explaining this.
	emit("WireGuardNT driver not yet loaded.")
	emit("It will be installed automatically when you create your first tunnel.")
	emit("No manual installation step is required on Windows.")
	emitInstallDone(true, "")
	return true, nil
}
