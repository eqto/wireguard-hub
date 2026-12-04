# Project Notes

## Git commit conventions

- IMPORTANT: Never add AI attribution to commit messages: no "Generated with" footers and no `Co-Authored-By` lines for any AI tool or agent. Write plain commit messages only.

## Workflow rule

Before starting any new task, re-read the UI flow document at
[`docs/ui-flow.md`](docs/ui-flow.md) and verify the change fits the existing
flow (entry points, modal ownership, store updates, status polling). If a
change affects navigation, server selection, modal lifecycle, or the
`selectedServerId`/`servers`/`loading`/`error` stores, update that document to
keep it accurate.

## UI flow reference

The full, user-facing UI flow documentation lives in
[`docs/ui-flow.md`](docs/ui-flow.md). It describes every view and modal, their
fields, and their actions. The summary below is a quick developer orientation
only — consult the full doc for field/action details.

- Root: `frontend/src/App.svelte` owns all top-level UI state (`viewMode`,
  `showAddServer`/`editingServer`, `showAddPeer`/`peerInterface`/`peerIsClient`,
  `showInterfaceModal`, `showConfigViewer`/`configData`, `showLocalSetup`,
  `pendingDelete`, `connecting`, `refreshTrigger`) and is the single source of
  truth for which modal is open.
- Layout: grid (`ServerGrid`) or sidebar (`Sidebar`) mode, persisted in
  `localStorage["wg-admin-view-mode"]`. Selecting a server opens
  `ServerDashboard` in the main area; a persistent `Terminal` sits at the
  bottom. `ThemeToggle` and `Toaster` are global overlays.
- Stores (`src/lib/stores/servers.ts`): `servers` (with `status:
  "untested" | "connected" | "offline"`), `selectedServerId`, `loading`,
  `error`, `theme` (+ `initTheme`/`toggleTheme`). Toast store:
  `src/lib/stores/toast.ts` (`showToast`).
- `ServerDashboard` polls `GetStatus` every 5s (silent) and renders branches:
  loading / WireGuard-not-installed install flow / no interfaces / interface
  cards (server vs client). Modals owned by `App.svelte`: `AddServerModal`,
  `AddPeerModal`, `InterfaceModal`, `ConfigViewer`, `LocalSetupModal`,
  `ConfirmDialog`. Owned by `ServerDashboard`: `EditPeerModal` and the inline
  stop/restart dialog.
- Backend services: `ServerService` (`internal/server/service`) and
  `WireguardService` (`internal/wireguard/service`) via generated bindings in
  `frontend/src/bindings/...`, unwrapped with `unwrapResponse`
  (`src/lib/utils.ts`). See the full doc for the method-to-UI mapping.

## Build commands

- **Frontend build**: `cd frontend && bun run build`
- **Frontend dev**: `cd frontend && bun run dev`
- **Go vet (cross-platform)**: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...`
- **Windows build (cross-compile from Linux)**:
  `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/wireguardhub.exe ./`
- **Windows build with Wails Taskfile**: `task windows:build` (also copies
  `wireguard.dll` to the output directory via `scripts/copy-dll.sh`)
- **Regenerate bindings**: `GOOS=windows GOARCH=amd64 wails3 generate bindings -d frontend/bindings`

## Windows-specific notes

- WireGuard management on Windows uses the `golang.zx2c4.com/wireguard/windows`
  driver API and Windows Service Control Manager (SCM) directly — no shell
  commands (`wg`, `wg-quick`, `systemctl`) are used.
- `wireguard.dll` (WireGuardNT driver) must be present in the executable's
  directory. Download it via `scripts/copy-dll.sh` or manually from
  <https://download.wireguard.com/wireguard-nt/wireguard-nt-1.1.zip>.
- Each tunnel runs as a separate Windows service (`WireGuardTunnel$<name>`)
  using the app's own executable with a `/tunnelservice <confpath>` argument.
- Config files are stored in `C:\Program Files\WireGuard\Data\Configurations\`
  (same as the official WireGuard app) for interoperability.
- Elevation is handled via `RelaunchAsAdmin` (ShellExecute "runas"), not via
  sudo credentials. The manifest uses `asInvoker`.
- Platform-specific code uses `//go:build windows` and `//go:build !windows`
  build tags. Key split files: `service_{unix,windows}.go`,
  `interface_{unix,windows}.go`, `peer_{unix,windows}.go`,
  `detect_{unix,windows}.go`, `install_{unix,windows}.go`,
  `paths_{unix,windows}.go`, `client_{unix,windows}.go` (local executor),
  `verify_{unix,windows}.go`, `elevate_{unix,windows}.go`,
  `autostart_{unix,windows}.go`, `platform_{unix,windows}.go`,
  `main_windows.go` / `main_other.go`.
