//go:build windows

package wireguard

import (
	"path/filepath"

	"golang.zx2c4.com/wireguard/windows/conf"
)

// configDir returns the directory where WireGuard .conf files are stored.
// On Windows, this is the same location as the official WireGuard app:
// C:\Program Files\WireGuard\Data\Configurations\. This is the default path
// used by the conf package (tunnelConfigurationsDirectory). We do NOT call
// conf.PresetRootDirectory() so we interoperate with the official app.
func configDir() string {
	dir, err := conf.ListConfigNames() // This ensures the directory is initialized
	_ = dir
	if err != nil {
		// Fall back to the known path if the conf package fails to resolve it.
		return filepath.Join("C:\\Program Files\\WireGuard\\Data\\Configurations")
	}
	// tunnelConfigurationsDirectory is not exported, but we can get the path
	// by loading any config and reading its path. Since there may be no configs
	// yet, we use the RootDirectory function instead.
	root, err := conf.RootDirectory(true)
	if err != nil {
		return filepath.Join("C:\\Program Files\\WireGuard\\Data\\Configurations")
	}
	return filepath.Join(root, "Configurations")
}

// configPath returns the full path to a WireGuard config file for the given
// interface name. On Windows, we use plain .conf (not .conf.dpapi encrypted)
// for v1 simplicity.
func configPath(name string) string {
	return filepath.Join(configDir(), name+".conf")
}
