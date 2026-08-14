//go:build !windows

package wireguard

import (
	"fmt"
	"strings"
	"time"

	"wireguardhub/internal/ssh"
)

// installApt installs WireGuard via apt-get. It runs apt-get update first,
// then apt-get install with a retry loop (up to 6 attempts, 5s apart) to
// handle the dpkg lock being held by another process.
func (s *Service) installApt(client ssh.Executor, emit func(string)) error {
	// Step 1: apt-get update
	if err := s.runInstallStep(client, "sudo env DEBIAN_FRONTEND=noninteractive DEBCONF_NONINTERACTIVE_SEEN=true apt-get update -y 2>&1", emit); err != nil {
		return err
	}
	// Step 2: apt-get install with retry for dpkg lock
	installCmd := "sudo env DEBIAN_FRONTEND=noninteractive DEBCONF_NONINTERACTIVE_SEEN=true apt-get install -y wireguard wireguard-tools 2>&1"
	var installErr error
	for attempt := 1; attempt <= 6; attempt++ {
		installErr = s.runInstallStep(client, installCmd, emit)
		if installErr == nil {
			break
		}
		errMsg := installErr.Error()
		if (strings.Contains(errMsg, "lock") || strings.Contains(errMsg, "held by process")) && attempt < 6 {
			emit(fmt.Sprintf("Waiting for package manager lock... (attempt %d/6)", attempt+1))
			time.Sleep(5 * time.Second)
			continue
		}
		break
	}
	return installErr
}
