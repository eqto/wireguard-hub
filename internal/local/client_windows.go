//go:build windows

package local

import (
	"fmt"
	"io"

	"wireguardhub/internal/ssh"
)

// execInternal is the Windows stub for local command execution. WireGuard on
// Windows uses a different management surface (the WireGuard app / wireguard.exe
// tunnel manager) than the Linux/macOS bash + sudo model, so local management
// is not supported on Windows yet. The stub lets the project cross-compile.
func (c *Client) execInternal(cmd string, input string) (string, string, error) {
	return "", "", fmt.Errorf("local management not supported on Windows yet")
}

// ExecStreaming is the Windows stub. See execInternal for rationale.
func (c *Client) ExecStreaming(cmd string, onLine func(string)) (io.Closer, error) {
	c.Emit(ssh.ExecEvent{Kind: "command", Command: cmd})
	err := fmt.Errorf("local management not supported on Windows yet")
	c.Emit(ssh.ExecEvent{Kind: "done", Error: err.Error()})
	return nil, err
}
