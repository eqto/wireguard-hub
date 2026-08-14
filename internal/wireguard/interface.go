//go:build !windows

// This file is kept for backward compatibility. All interface lifecycle
// methods have been moved to interface_unix.go. This file now only contains
// the build tag to exclude it from Windows builds.

package wireguard
