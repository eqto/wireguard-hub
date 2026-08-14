//go:build !windows

package wireguard

// configDir returns the directory where WireGuard .conf files are stored.
// On Unix, this is /etc/wireguard (the standard wg-quick location).
func configDir() string {
	return "/etc/wireguard"
}

// configPath returns the full path to a WireGuard config file for the given
// interface name.
func configPath(name string) string {
	return configDir() + "/" + name + ".conf"
}
