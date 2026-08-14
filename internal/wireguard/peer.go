//go:build !windows

// This file is kept for backward compatibility. All peer operations have
// been moved to peer_unix.go (Unix-specific) and peer_helpers.go (shared).
// This file now only contains the build tag to exclude it from Windows builds.

package wireguard
