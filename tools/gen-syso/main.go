// Command gen-syso generates Windows COFF resource (.syso) files that embed
// wireguard.dll as an RT_RCDATA resource. This is the Go equivalent of
// `windres -O coff resources.rc -o resources.syso` used by the official
// WireGuard Windows build.
//
// Usage:
//
//	gen-syso -dll <path-to-wireguard.dll> -arch <amd64|386|arm64> -o <output.syso>
//
// NOTE: This tool requires the rsrc/coff package which only supports numeric
// resource IDs. The WireGuardNT driver package uses a string name
// ("wireguard.dll") for FindResource. To use the embedded DLL, you need to
// either:
//  1. Use windres (MinGW) to generate the .syso with a string-named resource,
//     then build with -tags load_wgnt_from_rsrc
//  2. Use the default file-based loader (no build tag) and distribute
//     wireguard.dll alongside the executable
//
// This tool is provided for future use when string-named resource support
// is added. For now, the build uses the file-based loader.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	dllPath := flag.String("dll", "", "path to wireguard.dll")
	arch := flag.String("arch", "amd64", "target architecture (amd64, 386, arm64)")
	output := flag.String("o", "resource.syso", "output .syso file path")
	flag.Parse()

	_ = dllPath
	_ = arch
	_ = output

	fmt.Fprintln(os.Stderr, `
gen-syso: This tool is a placeholder for future COFF .syso generation.

Currently, the build uses the file-based DLL loader (dll_fromfile_windows.go),
which loads wireguard.dll from the application directory. No build tag is needed.

To embed wireguard.dll as a resource (single-file exe), you need:
  1. MinGW's windres to compile a .rc file to .syso, OR
  2. A modified version of this tool that supports string-named resources

The .rc file should contain:
  wireguard.dll RCDATA wireguard.dll

Then build with:
  go build -tags load_wgnt_from_rsrc

For now, copy wireguard.dll to the output directory alongside the exe.`)
	os.Exit(1)
}
