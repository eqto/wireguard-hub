//go:build !windows

package ssh

import (
	"strings"

	"wireguardhub/internal/models"
)

// VerifyWGAndSudo checks that WireGuard is installed and sudo works on the
// host. prefix is used in result messages (e.g. "SSH connected" or "Connected
// locally"). When requireSudoPassword is true and the user is not root, the
// check fails early if no sudo password is configured on an SSH client.
func VerifyWGAndSudo(client Executor, prefix string, requireSudoPassword bool) (models.TestConnectionResult, error) {
	stdout, _, err := client.Exec("wg --version")
	if err != nil {
		return models.TestConnectionResult{
			Success: true,
			Message: prefix + ", but WireGuard may not be installed. " + stdout,
		}, nil
	}

	uidOut, _, _ := client.Exec("id -u")
	isRoot := strings.TrimSpace(uidOut) == "0"

	if !isRoot {
		if requireSudoPassword {
			if c, ok := client.(*Client); ok && c.SudoPassword == "" {
				return models.TestConnectionResult{
					Success: false,
					Message: prefix + ", but no sudo password configured. Configure sudo credentials for this server.",
				}, nil
			}
		}
		_, stderr, err := client.Exec("sudo true")
		if err != nil {
			return models.TestConnectionResult{
				Success: false,
				Message: prefix + ", but sudo authentication failed: " + strings.TrimSpace(stderr),
			}, nil
		}
	}

	return models.TestConnectionResult{
		Success: true,
		Message: prefix + ". " + stdout,
	}, nil
}
