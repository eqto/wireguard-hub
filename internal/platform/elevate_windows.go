//go:build windows

package platform

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// IsElevated reports whether the current process is running with elevated
// (administrator) privileges. This is required for WireGuardNT driver
// operations (CreateAdapter, service management).
func IsElevated() bool {
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token); err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

// RelaunchAsAdmin restarts the current executable with administrator
// privileges via ShellExecute("runas"). The current process should exit
// after calling this (the caller is responsible for calling os.Exit).
func RelaunchAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Build the command line arguments (excluding the /tunnelservice check).
	var args string
	if len(os.Args) > 1 {
		for _, a := range os.Args[1:] {
			if a == "/tunnelservice" {
				continue
			}
			if args != "" {
				args += " "
			}
			args += syscall.EscapeArg(a)
		}
	}

	verb, _ := windows.UTF16PtrFromString("runas")
	exe16, _ := windows.UTF16PtrFromString(exe)
	var args16 *uint16
	if args != "" {
		args16, _ = windows.UTF16PtrFromString(args)
	}
	cwd, _ := os.Getwd()
	var cwd16 *uint16
	if cwd != "" {
		cwd16, _ = windows.UTF16PtrFromString(cwd)
	}

	// SW_SHOWNORMAL = 1
	_, _, err = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(
		uintptr(0),
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(exe16)),
		uintptr(unsafe.Pointer(args16)),
		uintptr(unsafe.Pointer(cwd16)),
		uintptr(1),
	)
	if err != nil {
		return fmt.Errorf("failed to relaunch as admin: %w", err)
	}
	return nil
}
