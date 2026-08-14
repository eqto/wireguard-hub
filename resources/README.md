# Resources

This directory contains resources needed for building WireguardHub on Windows.

## wireguard-nt/

The `wireguard-nt/` subdirectory contains the WireGuardNT driver DLL
(`wireguard.dll`) which is required for WireGuard management on Windows.

### Downloading the DLL

The DLL is not committed to the repository. Download it with:

```bash
cd resources/wireguard-nt
curl -sL https://download.wireguard.com/wireguard-nt/wireguard-nt-1.1.zip -o wgnt.zip
unzip -o wgnt.zip
```

This will extract `wireguard-nt/bin/{amd64,x86,arm64}/wireguard.dll`.

### How the DLL is used

WireguardHub uses the file-based DLL loader (the default in the
`golang.zx2c4.com/wireguard/windows/driver` package, without the
`load_wgnt_from_rsrc` build tag). The DLL is loaded at runtime via
`LoadLibraryEx` from the application directory.

The build script (`scripts/copy-dll.sh`) copies the appropriate
architecture-specific DLL to the output directory after building.

### Embedding the DLL (optional)

To embed the DLL as a resource in the executable (single-file distribution),
build with the `load_wgnt_from_rsrc` tag and use MinGW's `windres` to
generate a `.syso` file:

```bash
# Create resources.rc containing:
#   wireguard.dll RCDATA wireguard.dll

# Generate .syso for each architecture:
x86_64-w64-mingw32-windres -I resources/wireguard-nt/wireguard-nt/bin/amd64 \
  -i resources.rc -o resource_amd64.syso -O coff -c 65001

# Build with the tag:
GOOS=windows GOARCH=amd64 go build -tags load_wgnt_from_rsrc
```
