package wireguard

import (
	"fmt"

	"wireguardhub/internal/ssh"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (s *Service) InstallWireGuard(serverID string) (bool, error) {
	client, err := s.serverSvc.GetClient(serverID)
	if err != nil {
		emitInstallDone(false, err.Error())
		return false, err
	}

	emit := func(line string) {
		application.Get().Event.Emit("ssh-terminal", map[string]interface{}{
			"serverId": serverID,
			"kind":     "output",
			"line":     line,
		})
	}

	var installErr error
	switch detectPackageManager(client) {
	case "apt":
		installErr = s.installApt(client, emit)
	case "dnf":
		installErr = s.installDnf(client, emit)
	case "yum":
		installErr = s.installYum(client, emit)
	case "pacman":
		installErr = s.installPacman(client, emit)
	default:
		installErr = fmt.Errorf("no supported package manager found (apt/dnf/yum/pacman)")
	}

	if installErr != nil {
		emitInstallDone(false, installErr.Error())
		return false, installErr
	}
	emitInstallDone(true, "")
	return true, nil
}

// runInstallStep runs cmd via ExecStreaming, tracking the session for
// cancellation (s.session) and clearing it on completion. Returns nil on
// success.
func (s *Service) runInstallStep(client ssh.Executor, cmd string, emit func(string)) error {
	session, err := client.ExecStreaming(cmd, emit)
	s.mu.Lock()
	s.session = session
	s.mu.Unlock()
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.session = nil
	s.mu.Unlock()
	return nil
}

// emitInstallDone emits the wg-install-done event with the given result.
func emitInstallDone(success bool, errMsg string) {
	data := map[string]interface{}{"success": success}
	if errMsg != "" {
		data["error"] = errMsg
	}
	application.Get().Event.Emit("wg-install-done", data)
}

func (s *Service) CancelInstall() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session != nil {
		s.session.Close()
		s.session = nil
	}
	return true, nil
}
