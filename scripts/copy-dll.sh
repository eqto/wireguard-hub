#!/bin/bash
# copy-dll.sh copies the appropriate wireguard.dll to the output directory
# based on the target architecture. The DLL is loaded by the WireGuardNT
# driver package via LoadLibraryEx (file-based loader, no build tag needed).
#
# Usage: ./scripts/copy-dll.sh <output-dir> <arch>
#   <output-dir>  Directory where the executable is placed
#   <arch>        Target architecture (amd64, 386, arm64)

set -e

OUTPUT_DIR="${1:-.}"
ARCH="${2:-amd64}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DLL_DIR="$PROJECT_ROOT/resources/wireguard-nt/wireguard-nt/bin"

case "$ARCH" in
    amd64)
        DLL_SRC="$DLL_DIR/amd64/wireguard.dll"
        ;;
    386|x86)
        DLL_SRC="$DLL_DIR/x86/wireguard.dll"
        ;;
    arm64)
        DLL_SRC="$DLL_DIR/arm64/wireguard.dll"
        ;;
    *)
        echo "error: unsupported architecture: $ARCH" >&2
        exit 1
        ;;
esac

if [ ! -f "$DLL_SRC" ]; then
    echo "error: wireguard.dll not found at $DLL_SRC" >&2
    echo "Run: cd resources/wireguard-nt && curl -sL https://download.wireguard.com/wireguard-nt/wireguard-nt-1.1.zip -o wgnt.zip && unzip -o wgnt.zip" >&2
    exit 1
fi

mkdir -p "$OUTPUT_DIR"
cp "$DLL_SRC" "$OUTPUT_DIR/wireguard.dll"
echo "Copied wireguard.dll ($ARCH) to $OUTPUT_DIR"
