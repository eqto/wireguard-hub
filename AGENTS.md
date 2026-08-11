# Project Notes

## Git commit conventions

- Do NOT add the "Generated with Devin" footer or the `Co-Authored-By: Devin` line to commit messages. Write plain commit messages only.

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
