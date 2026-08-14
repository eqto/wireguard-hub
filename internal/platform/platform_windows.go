//go:build windows

package platform

// GetPlatform returns the current platform identifier. Used by the frontend
// to decide which dashboard variant to show.
func GetPlatform() string {
	return "windows"
}
