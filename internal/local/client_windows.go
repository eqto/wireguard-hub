//go:build windows

package local

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os/exec"

	"wireguardhub/internal/ssh"
)

// commandExistsCmd returns the shell command to check if a binary exists on PATH.
func commandExistsCmd(name string) string {
	return "where.exe " + name
}

// execInternal runs a command locally via PowerShell and returns
// stdout/stderr/error without emitting any terminal events.
//
// On Windows, WireGuard interface/peer/status operations are handled directly
// via the WireGuardNT driver API (see internal/wireguard/*_windows.go), so
// this executor is only used for non-WireGuard commands like hostname lookup
// and OS version detection. Commands are run via powershell.exe -NoProfile
// -Command, which is the Windows equivalent of bash -c.
func (c *Client) execInternal(cmd string, input string) (string, string, error) {
	ec := exec.Command("powershell.exe", "-NoProfile", "-NoLogo", "-Command", cmd)

	var stdout, stderr bytes.Buffer
	ec.Stdout = &stdout
	ec.Stderr = &stderr
	if input != "" {
		ec.Stdin = bytes.NewBufferString(input)
	}

	err := ec.Run()
	return stdout.String(), stderr.String(), err
}

// processCloser wraps an os/exec.Cmd process so it can be used as io.Closer
// for cancellation (kills the process).
type processCloser struct {
	cmd *exec.Cmd
}

func (p *processCloser) Close() error {
	if p.cmd != nil && p.cmd.Process != nil {
		return p.cmd.Process.Kill()
	}
	return nil
}

// ExecStreaming runs a command locally via PowerShell and calls onLine for
// each line of stdout/stderr. Returns an io.Closer that can be used to cancel
// the command.
func (c *Client) ExecStreaming(cmd string, onLine func(string)) (io.Closer, error) {
	c.Emit(ssh.ExecEvent{Kind: "command", Command: cmd})

	ec := exec.Command("powershell.exe", "-NoProfile", "-NoLogo", "-Command", cmd)

	pr, pw := io.Pipe()
	ec.Stdout = pw
	ec.Stderr = pw

	done := make(chan struct{})
	go func() {
		defer close(done)
		scanner := bufio.NewScanner(pr)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if onLine != nil {
				onLine(line)
			} else {
				c.Emit(ssh.ExecEvent{Kind: "output", Line: line})
			}
		}
	}()

	err := ec.Start()
	if err != nil {
		pw.Close()
		c.Emit(ssh.ExecEvent{Kind: "done", Error: err.Error()})
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	go func() {
		ec.Wait()
		pw.Close()
		<-done
		errMsg := ""
		if ec.ProcessState != nil && !ec.ProcessState.Success() {
			errMsg = fmt.Sprintf("exit status %d", ec.ProcessState.ExitCode())
		}
		c.Emit(ssh.ExecEvent{Kind: "done", Error: errMsg})
	}()

	return &processCloser{cmd: ec}, nil
}
