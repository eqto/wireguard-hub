//go:build windows

package ssh

import (
	"fmt"

	"wireguardhub/internal/models"
	"wireguardhub/internal/platform"

	"golang.zx2c4.com/wireguard/windows/driver"
)

// VerifyWGAndSudo checks that the process is running elevated and the
// WireGuardNT driver is available. On Windows, there is no sudo — elevation
// is per-process. The app must run as administrator for driver operations.
//
// prefix is used in result messages (e.g. "Connected locally").
// requireSudoPassword is ignored on Windows (no sudo concept).
func VerifyWGAndSudo(client Executor, prefix string, requireSudoPassword bool) (models.TestConnectionResult, error) {
	if !platform.IsElevated() {
		return models.TestConnectionResult{
			Success: false,
			Message: prefix + ", but not running as Administrator. Please restart WireguardHub elevated.",
		}, nil
	}

	// Check if the WireGuardNT driver is loaded. If not, the user needs to
	// create their first tunnel (CreateAdapter auto-installs the driver).
	_, err := driver.RunningVersion()
	if err != nil {
		return models.TestConnectionResult{
			Success: true,
			Message: prefix + ", but WireGuard driver not installed. Create a tunnel to install it.",
		}, nil
	}

	version := driver.Version()
	if version == "" {
		version = "unknown"
	}

	return models.TestConnectionResult{
		Success: true,
		Message: fmt.Sprintf("%s. Running elevated, WireGuard driver %s available.", prefix, version),
	}, nil
}
