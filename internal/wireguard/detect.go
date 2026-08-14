//go:build !windows

// This file is kept for backward compatibility. The detect functions have
// been moved to detect_unix.go. This file now only contains the build tag
// to exclude it from Windows builds.

package wireguard
