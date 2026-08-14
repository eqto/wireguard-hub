package local

import (
	"fmt"

	"wireguardhub/internal/ssh"
)

// Client executes commands on the local machine via os/exec.
// It implements ssh.Executor so that wireguard.Service can use it
// interchangeably with the SSH client.
type Client struct {
	*ssh.BaseExecutor
}

// NewClient creates a local execution client. The sudoPassword is used
// to handle sudo commands the same way the SSH client does (sudo -S with
// password piped via stdin).
func NewClient(sudoPassword string) *Client {
	return &Client{BaseExecutor: &ssh.BaseExecutor{SudoPassword: sudoPassword}}
}

func (c *Client) Exec(cmd string) (string, string, error) {
	return c.ExecWithInput(cmd, "")
}

// ExecF is a printf-style wrapper around Exec.
func (c *Client) ExecF(format string, args ...any) (string, string, error) {
	return c.Exec(fmt.Sprintf(format, args...))
}

// ExecSilentF is a printf-style wrapper around ExecSilent.
func (c *Client) ExecSilentF(format string, args ...any) (string, string, error) {
	return c.ExecSilent(fmt.Sprintf(format, args...))
}

// ExecWithInputF is a printf-style wrapper around ExecWithInput.
// input is passed first so the variadic args slice can be last.
func (c *Client) ExecWithInputF(input, format string, args ...any) (string, string, error) {
	return c.ExecWithInput(fmt.Sprintf(format, args...), input)
}

// ExecWithInputSilentF is a printf-style wrapper around ExecWithInputSilent.
// input is passed first so the variadic args slice can be last.
func (c *Client) ExecWithInputSilentF(input, format string, args ...any) (string, string, error) {
	return c.ExecWithInputSilent(fmt.Sprintf(format, args...), input)
}

func (c *Client) ExecWithInput(cmd string, input string) (string, string, error) {
	return c.ExecWithEmit(c.execInternal, cmd, input)
}

// ExecSilent runs a command without emitting terminal events.
func (c *Client) ExecSilent(cmd string) (string, string, error) {
	return c.ExecWithInputSilent(cmd, "")
}

// CommandExists checks whether a binary is available on the server's PATH.
// The actual command used is platform-specific (command -v on Unix,
// where.exe on Windows) — see commandExistsCmd in the platform-specific files.
func (c *Client) CommandExists(name string) bool {
	_, _, err := c.ExecSilent(commandExistsCmd(name))
	return err == nil
}

// ExecWithInputSilent runs a command with stdin input without emitting
// terminal events. Use for commands that handle sensitive data.
func (c *Client) ExecWithInputSilent(cmd string, input string) (string, string, error) {
	return c.execInternal(cmd, input)
}

func (c *Client) IsConnected() bool {
	return true
}

func (c *Client) Close() error {
	return nil
}

// Compile-time assertion that Client implements ssh.Executor.
var _ ssh.Executor = (*Client)(nil)
