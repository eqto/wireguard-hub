//go:build !windows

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
	return "command -v " + name
}

// execInternal runs a command locally and returns stdout/stderr/error
// without emitting any terminal events.
func (c *Client) execInternal(cmd string, input string) (string, string, error) {
	if ssh.NeedsSudoPassword(cmd) && c.SudoPassword == "" {
		return "", "", fmt.Errorf("no sudo password configured")
	}
	finalCmd, finalInput := c.RewriteSudo(cmd, input)

	ec := exec.Command("bash", "-c", finalCmd)

	var stdout, stderr bytes.Buffer
	ec.Stdout = &stdout
	ec.Stderr = &stderr
	if finalInput != "" {
		ec.Stdin = bytes.NewBufferString(finalInput)
	}

	err := ec.Run()
	return stdout.String(), stderr.String(), err
}

// processCloser wraps an os/exec.Cmd process so it can be used as io.Closer
// for cancellation (sends SIGTERM to the process).
type processCloser struct {
	cmd *exec.Cmd
}

func (p *processCloser) Close() error {
	if p.cmd != nil && p.cmd.Process != nil {
		return p.cmd.Process.Kill()
	}
	return nil
}

func (c *Client) ExecStreaming(cmd string, onLine func(string)) (io.Closer, error) {
	c.Emit(ssh.ExecEvent{Kind: "command", Command: cmd})

	if ssh.NeedsSudoPassword(cmd) && c.SudoPassword == "" {
		return nil, fmt.Errorf("no sudo password configured")
	}
	finalCmd, finalInput := c.RewriteSudo(cmd, "")

	ec := exec.Command("bash", "-c", finalCmd)

	if finalInput != "" {
		ec.Stdin = bytes.NewBufferString(finalInput)
	}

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
