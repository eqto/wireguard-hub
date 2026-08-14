package wireguard

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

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
