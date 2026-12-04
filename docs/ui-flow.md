# UI Flow

This document describes every view and modal in the WireguardHub desktop app,
the fields each one shows, and the actions a user can take. It is intended as a
user-facing reference as well as a developer guide for keeping the UI
consistent.

The app is a Svelte 5 frontend embedded in a Wails desktop shell. The root
component is `frontend/src/App.svelte`, which owns all top-level state and
decides which view or modal is visible. Backend calls go through generated
bindings under `frontend/src/bindings/...` and are unwrapped with
`unwrapResponse` (see `frontend/src/lib/utils.ts`).

## System tray and window lifecycle

The app registers a system tray icon (built from `build/icon.png`) with a
tooltip "WireguardHub — click to show/hide". Clicking the tray icon opens a
**dynamic menu** whose contents depend on the local machine's state:

- When local management is **not** configured (no sudo credentials on Unix,
  or not elevated on Windows), the menu contains only **Show WireguardHub**
  and **Quit**.
- When local management **is** configured, the menu lists each local
  WireGuard interface as a **submenu** titled with its name and current
  state, e.g. `● wg0 (Online)` or `○ wg0 (Offline)`. On Unix, interfaces are
  discovered from `/etc/wireguard/*.conf`; on Windows, from the WireGuard
  config directory (`C:\Program Files\WireGuard\Data\Configurations\`).
  Expanding the submenu shows a disabled status line and two action items:
  **Connect** and **Disconnect**. Only the applicable action is enabled
  (Connect when offline, Disconnect when online). Clicking the enabled
  action toggles the interface directly
  (`BringUpInterface`/`BringDownInterface` on the local machine) and
  refreshes the menu — it does **not** open or focus the main window. The
  window is opened via the separate **Show WireguardHub** item.

The menu is rebuilt every 5 seconds by a background goroutine (using silent
execs so the Terminal panel is not polluted), so bringing an interface up or
down is reflected in the tray within a few seconds. The **Show WireguardHub**
menu item reveals and focuses the window; **Quit** terminates the app.

Closing the main window (the `WindowClosing` event) is intercepted: the event
is cancelled and the window is hidden to the tray instead of quitting. The app
only terminates via the tray's **Quit** menu item. On macOS,
`ApplicationShouldTerminateAfterLastWindowClosed` is `false` to match this
behavior.

### Startup auto-login

On startup, after loading the server list, the app checks
`GetLocalConfig`. If saved local sudo credentials exist (`configured` is
true), it automatically calls `GetStatus("local")` to bring the local
server online (its status dot turns green/red accordingly) but does **not**
navigate to the local dashboard — the user stays on the server list page.
If the auto-login fails (e.g. wrong saved password), the failure is
silently ignored: the local server is marked `offline` and the user stays on
the server list with no modal or toast. If no saved credentials exist, the
app stays on the server list as before.

## Navigation overview

The app has two layout modes, toggled by a button in the top-left of the server
list and persisted in `localStorage["wg-admin-view-mode"]` (default `grid`):

- **Grid view** — `ServerGrid` shows servers as cards. Selecting a card opens
  `ServerDashboard` in place of the grid.
- **Sidebar view** — `Sidebar` shows servers as a list on the left. The main
  area shows `ServerDashboard` when a server is selected, otherwise an empty
  "Select a server to get started" state.

Switching layout mode also clears the current selection.

### Session credentials

The Go backend is the single source of truth for remote-server credentials.
The frontend never stores the username or password itself — it only holds them
in transient form-state inside the credential input modals and passes them
straight to backend methods. The backend keeps two kinds of credentials:

- **Persisted** — saved to the config file when the user checks "Save password"
  in `CredentialDialog` (or fills the password field in `AddServerModal`).
  These survive app restarts.
- **Session-only** — held in memory in the backend's `sessionCreds` map when
  the user connects with "Save password" unchecked. They are dropped on
  disconnect or when the app exits, and never written to disk.

Once a remote server has been connected (with or without saved password),
re-selecting it from the server list reuses the existing credentials and goes
straight to the dashboard without re-prompting. The frontend asks the backend
`HasServerSessionCredentials` to decide whether to skip the credential dialog;
it never inspects or holds the credentials itself. To force a re-prompt, the
user clicks **Disconnect** in the dashboard (see below), which calls
`ClearServerSessionCredentials` on the backend, resets the server's status dot
to `untested`, and returns to the server list.

A persistent **Terminal** panel sits at the bottom of the window in both modes,
showing live SSH/WireGuard command output for the selected server. A floating
**ThemeToggle** button (bottom-right) switches between dark and light themes
(persisted in `localStorage["wg-admin-theme"]`). Toast notifications appear
bottom-right via **Toaster**.

### Server status lifecycle

Each server in the list has a colored status dot:

| Status      | Meaning                                              | Color   |
| ----------- | ---------------------------------------------------- | ------- |
| `untested`  | Just loaded from storage, not yet contacted          | neutral |
| `connected` | Last `GetStatus` call succeeded                      | green   |
| `offline`   | Last `GetStatus` call failed                         | red     |

The dashboard polls `GetStatus` every 5 seconds (silently, without a spinner)
to keep handshake freshness and status up to date.

---

## Views

### 1. Server Grid (`ServerGrid.svelte`)

Shown in grid layout mode when no server is selected.

**Header**

- WireguardHub title with shield icon.
- View toggle button (switch to sidebar view).
- "Add Server" button (primary).

**Server cards** (3-column grid, one per server)

- Status dot (color from status).
- Icon: Monitor for the local machine, Server otherwise.
- Hover actions (top-right of card):
  - Local machine: **Configure** (gear) — opens `LocalSetupModal`.
  - Remote server: **Edit** (pencil) — opens `AddServerModal` in edit mode.
  - Remote server: **Delete** (trash) — opens `ConfirmDialog` to delete.
- Server name.
- Subtitle: `This machine` for local, `username@host:port` for remote.
- Clicking a card selects the server (disabled while that server is currently
  connecting, shown by a spinner replacing its icon).

### 2. Sidebar (`Sidebar.svelte`)

Shown on the left in sidebar layout mode. Width 280px.

**Header**

- Shield icon + "WireguardHub" title.
- View toggle button (switch to grid view).

**Server list**

- Empty state: "No servers yet — Click + to add one".
- Each row: status dot, name, host subtitle (`This machine` or
  `host:port`, with `via <jumpName>` when a jump host is used), and hover
  actions:
  - Local: **Configure** (gear) — opens `LocalSetupModal`.
  - Remote: **Edit** (pencil) and **Delete** (trash).
- Clicking a row selects the server.

**Footer**

- "Add Server" button (primary, full width).

### 3. Server Dashboard (`ServerDashboard.svelte`)

Shown whenever a server is selected. This is the main workspace for managing
WireGuard on a single host.

**Header**

- Back button (grid mode only) — returns to the server list.
- Server name + subtitle (`This machine` or `username@host:port`).
- Server info (when status loaded): OS, hostname, server IP.
- **Refresh** button — re-runs `GetStatus` with a loading spinner.
- **Edit** (pencil) and **Delete** (trash) — remote servers only.
- **Disconnect** (log-out, remote servers only) — clears the backend's
  in-memory session credentials for this server, resets its status dot to
  `untested`, and returns to the server list. Re-selecting the server will
  re-prompt for credentials. This is the way to "log out" of a server whose
  password was not saved.

**Body branches** (first match wins):

1. **Loading** (`isLoading && !status`): centered spinner.
2. **WireGuard not installed** (`wgNotInstalled`): install flow with four
   sub-states:
   - Initial: "WireGuard is not installed on this server" + **Install
     WireGuard** button.
   - Installing: spinner + "Installing WireGuard... Check terminal for
     output." + **Cancel** button.
   - Success: spinner + "WireGuard installed successfully. Refreshing..."
     (auto-refreshes after 1.5s).
   - Failed/cancelled: "Installation failed or cancelled. Check terminal for
     details." + **Retry Install** button.
   - Install progress is streamed to the Terminal panel via the Wails
     `wg-install-done` event.
3. **No interfaces** (`interfaces.length === 0`): empty state + **Create
   Interface** button (opens `InterfaceModal`).
4. **Interface list**: a toolbar with **Create Interface**, then one card per
   interface (see below).

#### Server interface card (`iface.listenPort > 0`)

A WireGuard interface that listens for incoming peer connections.

- **Title row**: interface name + badge — `Offline` (red) when not running,
  `Port <n>` (neutral) when running.
- **Actions** (right side):
  - **Add Peer** (primary, small) — only when online; opens `AddPeerModal`
    with `isClientInterface = false`.
  - RX / TX stats (`rxBytes / txBytes`) — only when online.
  - **View Config** (file icon) — opens `ConfigViewer` with the interface's
    `*.conf` content.
  - **Sync Config** (sync icon, online only) — runs `SyncConfig` to apply
    on-disk config changes to the running interface.
  - **systemd toggle** (only if `status.hasSystemd`):
    - Enabled: plug-zap icon (green) — click to **Disable** autostart.
    - Disabled: plug icon (muted) — click to **Enable** autostart on boot.
  - **Start** (power, green) when offline — runs `BringUpInterface`.
  - **Stop** (power, red) when online — opens the in-dashboard Stop dialog.
- **Public Key** line: the interface's public key, or `(not running)`.
- **Peer section**:
  - When online: a `PeerTable` listing peers with edit/remove actions.
  - When offline: a read-only peer list (name, endpoint, allowed-IPs chips),
    or "No peers configured. Bring up the interface to start using it."

#### Client interface card (`iface.listenPort === 0`)

A WireGuard interface that connects out to a remote server (single server
peer).

- **Title row**: interface name + status dot when online — green
  (Connected) if any peer handshake is fresh, red (Disconnected) otherwise.
  No dot when offline.
- **Actions** (right side):
  - RX / TX stats — only when online.
  - **View Config** — opens `ConfigViewer`.
  - **Sync Config** — online only.
  - **systemd toggle** — same as server interface card.
  - **Start** / **Stop** — same as server interface card.
- **Public Key** line.
- **Server peer block** (always shown):
  - If a server peer exists: Server Address, Allowed IPs (chips), Name,
    Description, Public Key, and an **Edit** (pencil) button — opens
    `EditPeerModal` with `isClientInterface = true`.
  - If no server peer: "No server peer configured." + a **Configure**
    (pencil) button — opens `EditPeerModal` pre-filled with empty fields to
    create the server peer.

#### Peer Table (`PeerTable.svelte`)

Used by server interface cards when online. Columns:

| Column       | Content                                                  |
| ------------ | -------------------------------------------------------- |
| Name         | Peer name, or truncated public key if unnamed            |
| Public Key   | Truncated key (full key in tooltip)                      |
| Endpoint     | Peer endpoint, or `-`                                    |
| Allowed IPs  | Sorted IP chips, or `-`                                  |
| Handshake    | Relative time of latest handshake                        |
| RX           | Received bytes (formatted)                               |
| TX           | Transferred bytes (formatted)                            |
| Actions      | **Edit** (pencil) + **Remove** (trash) per row           |

Empty state: "No peers connected".

- **Edit** — opens `EditPeerModal` (server-peer mode).
- **Remove** — calls `RemovePeer` then reloads status.

#### In-dashboard Stop dialog

Inline modal shown when **Stop** is clicked on any interface. Title:
"Stop Interface `<name>`?". Message: "This will bring down the WireGuard
interface. Choose an action below." Buttons:

- **Cancel** — closes the dialog without action.
- **Restart** — runs `RestartInterface` then reloads status.
- **Stop** — runs `BringDownInterface` then reloads status.

---

## Modals

All modals close on `Escape` and on overlay click (except `LocalSetupModal`,
which only closes on `Escape`/explicit Cancel — overlay click does not close
it). Modals are owned by `App.svelte` unless noted otherwise.

### Add Server / Edit Server (`AddServerModal.svelte`)

Title: "Add Server" or "Edit Server" depending on whether the `server` prop is
provided.

**Fields**

| Field                       | Type     | Default        | Notes                                              |
| --------------------------- | -------- | -------------- | -------------------------------------------------- |
| Name                        | text     | `""`           | Required.                                           |
| Hostname or IP Address      | text     | `""`           | Required.                                           |
| Port                        | number   | `22`           | Required.                                           |
| Connect via (optional)      | select   | `""` (direct)  | Only shown if jump-host candidates exist. Lists    |
|                             |          |                | servers that are not the edited server and do not  |
|                             |          |                | themselves use a jump host (single-hop only).      |
| Username                    | text     | `"root"`       | Required.                                           |
| Auth Method                 | radio    | `"password"`   | `password` or `key`.                               |
| Password                    | password | `""`           | Shown when auth method is `password`.              |
| Private Key                 | textarea | `""`           | Shown when auth method is `key`.                   |
| Passphrase (optional)       | password | `""`           | Shown when auth method is `key`.                   |

**Test result banner** — shown after Test or a failed Save, green on success,
red on failure.

**Actions**

- **Test Connection** (secondary) — disabled while testing or if host/username
  are empty. Calls `ServerService.TestConnection` and shows the result banner.
- **Cancel** — closes the modal without saving.
- **Add** / **Update** (primary) — disabled while saving or if
  name/host/username are empty. Runs `TestConnection` first; if it fails, shows
  an error toast and banner and does **not** save. On success calls `onSave`
  which dispatches `AddServer` or `UpdateServer` and reloads the server list.

### Add Peer (`AddPeerModal.svelte`)

Title: "Add Peer to `<interface>`" (or "Add Server Peer to `<interface>`" when
adding to a client interface).

**Fields**

| Field                          | Type   | Default        | Notes                                              |
| ------------------------------ | ------ | -------------- | -------------------------------------------------- |
| Public Key                     | text   | `""`           | Mono font. Click **Generate** to auto-generate on  |
|                                |        |                | the server, or paste an existing key.              |
| Allowed IPs (comma-separated)  | text   | `"10.0.0.2/32"`| Parsed into a list on submit.                      |
| Preshared Key (optional)       | text   | `""`           | Mono font. Leave empty for none.                   |
| Endpoint                       | text   | `""`           | Label says "(required)" for client interfaces,     |
|                                |        |                | "(optional)" otherwise. Placeholder                |
|                                |        |                | `peer.example.com:51820`.                          |
| Keepalive                      | number | `0`            | Persistent keepalive interval.                     |

**Success view** — after a successful `AddPeer`, the form is replaced by a
"Peer added successfully! Client config:" view showing the generated client
config in a `<pre>` block with a **Copy** button (shows a check icon for 2s
after copying) and a **Done** button.

**Actions**

- **Generate** (secondary, next to Public Key) — calls `GenerateKeyPair` on
  the server and fills the public key.
- **Cancel** — closes the modal.
- **Add Peer** (primary) — disabled while adding, if public key or allowed
  IPs are empty, or (for client interfaces) if endpoint is empty. Calls
  `AddPeer`; on success calls `onAdded` (which bumps `refreshTrigger` so the
  dashboard reloads).

### Create Interface (`InterfaceModal.svelte`)

A private key is auto-generated on mount.

**Fields**

| Field                | Type     | Default        | Notes                                              |
| -------------------- | -------- | -------------- | -------------------------------------------------- |
| Mode                 | toggle   | `"server"`     | `server` or `client`.                              |
| Server Address       | text     | `""`           | Client mode only. Required. Placeholder            |
|                      |          |                | `vpn.example.com:51820`.                           |
| Interface Name       | text     | `"wg0"`        | Required.                                           |
| Listen Port          | number   | `51820`        | Server mode only. Required.                         |
| Address              | text     | `"10.0.0.1/24"`| Interface address.                                 |
| Private Key          | text     | auto-generated | Mono font. **Generate** button re-rolls the key.   |
| Start as systemd     | checkbox | `false`        | When enabled, managed via                          |
| service              |          |                | `wg-quick@<name>` and autostarts on boot.          |
|                      |          |                | Requires systemd on the server.                    |

**Actions**

- **Generate** (secondary, next to Private Key) — re-runs `GenerateKeyPair`.
- **Cancel** — closes the modal.
- **Create** (primary) — disabled while creating, if name is empty, if
  (server mode) listen port is empty, or if (client mode) endpoint is empty.
  Calls `CreateInterface`; on success calls `onCreated` (bumps
  `refreshTrigger`) and closes.

### Edit Peer / Server Configuration (`EditPeerModal.svelte`)

Owned by `ServerDashboard` (not `App.svelte`). Title: "Edit Peer" for server
peers, "Server Configuration" for client interfaces.

**Server peer mode** (`isClientInterface = false`)

| Field        | Type | Default         | Notes                                  |
| ------------ | ---- | --------------- | -------------------------------------- |
| Public Key   | read-only display | —    | Shown as "Public Key: <key>" (mono).   |
| Name         | text | peer's name     | Optional peer display name.            |
| Description  | text | peer's desc     | Optional peer description.             |

**Client interface mode** (`isClientInterface = true`)

| Field           | Type     | Default         | Notes                                  |
| --------------- | -------- | --------------- | -------------------------------------- |
| Public Key      | text     | peer's key      | Editable; if changed, sent as          |
|                 |          |                 | `newPublicKey`.                        |
| Server Address  | text     | peer's endpoint | Placeholder `vpn.example.com:51820`.   |
| Allowed IPs     | chips    | peer's IPs      | Add via input + Enter/comma or the +   |
|                 |          |                 | button; remove via the x on each chip. |
|                 |          |                 | Sorted with `sortIPs`.                 |

In client mode, saving also sets `restart: true` so the interface restarts
with the new peer settings.

**Actions**

- **Cancel** — closes the modal.
- **Save** (primary) — disabled while saving. Calls `UpdatePeerMeta`; on
  success calls `onSaved` (reloads dashboard status) and closes.

### Config Viewer (`ConfigViewer.svelte`)

Read-only display of a WireGuard config file.

- Title: `<name>.conf`.
- **Copy** button (secondary, small) — copies the content to clipboard, shows
  "Copied" with a check icon for 2s.
- **Close** (x) — closes the modal.
- Body: the config content in a monospace `<pre>` block.

### Local Management Setup (`LocalSetupModal.svelte`)

Configures local WireGuard management. The modal adapts to the platform
(detected via `GetPlatform`):

**Unix path** — configures sudo credentials. On mount, loads any saved
`GetLocalConfig` (username + `configured` flag) and focuses the username
input.

| Field            | Type     | Default | Notes                                  |
| ---------------- | -------- | ------- | -------------------------------------- |
| Sudo Username    | text     | `""`    | Prefilled from saved config if any.    |
| Sudo Password    | password | `""`    | Required. Enter submits.               |
| Save password    | checkbox | `false` | If checked, persists credentials via   |
|                  |          |         | `SaveLocalConfig`.                     |

**Windows path** — checks administrator elevation status. If not elevated,
shows a "Relaunch as Administrator" button (calls `RelaunchAsAdmin`). If
elevated, shows a success banner and an autostart checkbox (calls
`SetAutoStart`). No username/password fields are shown.

**Test result banner** — green on success, red on failure (only failures are
shown; success closes the modal).

**Actions**

- **Cancel** — closes the modal (Unix and elevated Windows only).
- **Open** / **Connect** (primary) — Unix: disabled while saving or if
  password is empty. Calls `SetLocalSessionCredentials`, then verifies with
  `GetStatus("local")`. On success optionally saves credentials and calls
  `onConfigured`. On failure clears session credentials and shows the error
  banner. Windows (elevated): verifies with `GetStatus("local")` and calls
  `onConfigured`.
- **Relaunch as Administrator** (Windows, not elevated) — calls
  `RelaunchAsAdmin`; the app exits and relaunches with elevated privileges.

### Confirm Dialog (`ConfirmDialog.svelte`)

Generic confirmation modal. Currently used by `App.svelte` for server
deletion.

**Props**

| Prop          | Default    | Notes                                              |
| ------------- | ---------- | -------------------------------------------------- |
| title         | "Confirm"  | Dialog title.                                      |
| message       | —          | Body message.                                      |
| confirmLabel  | "Confirm"  | Confirm button text.                               |
| cancelLabel   | "Cancel"   | Cancel button text.                                |
| danger        | `true`     | When true, confirm button uses the danger style    |
|               |            | (red) and the alert icon is red.                   |

**Actions**

- **Cancel** — calls `onCancel`.
- **Confirm** — calls `onConfirm`.

For server deletion: title "Delete server", message
`Are you sure you want to delete "<name>"? This cannot be undone.`,
confirmLabel "Delete", danger. Confirming calls `DeleteServer`, clears the
selection, and reloads the server list.

---

## Global overlays

### Terminal (`Terminal.svelte`)

Persistent panel at the bottom of the window. Subscribes to the Wails
`ssh-terminal` event and appends each line (with kind/command/error) to a
per-server log. Only shows entries for the currently selected server.

- **Toggle** (chevron) — expand/collapse the panel.
- **Clear** (trash) — clears the log for the selected server.
- Auto-scrolls to the bottom when expanded and new output arrives.

### Theme Toggle (`ThemeToggle.svelte`)

Floating button at bottom-right. Shows a Sun icon in dark mode and a Moon
icon in light mode. Clicking calls `toggleTheme`, which flips the theme,
persists it to `localStorage["wg-admin-theme"]`, and toggles the `dark` class
on `<html>`.

### Toaster (`Toaster.svelte`)

Renders toasts from the toast store (`showToast(message, kind)`). Toasts
appear bottom-right, stacked, with a colored left border by kind (`error` =
red, `success` = green, `info` = accent). Each toast has a **Dismiss** (x)
button.

---

## Backend services

All UI actions ultimately call one of two generated Wails services.

### `ServerService` (`internal/server/service`)

| Method                          | Used by                                  |
| ------------------------------- | ---------------------------------------- |
| `GetServers`                    | `App.loadServers`                        |
| `AddServer`                     | `AddServerModal` -> `App.handleSaveServer` |
| `UpdateServer`                  | `AddServerModal` -> `App.handleSaveServer` |
| `DeleteServer`                  | `App.confirmDeleteServer`                |
| `TestConnection`                | `AddServerModal` (Test + Save)           |
| `GetLocalConfig`                | `App.handleSelectServer`, `LocalSetupModal` |
| `SetLocalSessionCredentials`    | `LocalSetupModal.handleSave`             |
| `SaveLocalConfig`               | `LocalSetupModal.handleSave`             |
| `ClearLocalSessionCredentials`  | `LocalSetupModal.handleSave` (on failure) |
| `GetPlatform`                   | `LocalSetupModal.onMount`                |
| `IsAutoStartEnabled`            | `LocalSetupModal.onMount` (Windows)      |
| `SetAutoStart`                  | `LocalSetupModal.handleToggleAutoStart` (Windows) |
| `RelaunchAsAdmin`               | `LocalSetupModal.handleRelaunchAsAdmin` (Windows) |

### `WireguardService` (`internal/wireguard/service`)

| Method                | Used by                                          |
| --------------------- | ------------------------------------------------ |
| `GetStatus`           | `App.handleSelectServer`, `ServerDashboard.loadStatus`, `LocalSetupModal` |
| `SyncConfig`          | `ServerDashboard.handleSyncConfig`               |
| `GetInterfaceConfig`  | `ServerDashboard.handleViewConfig`               |
| `BringUpInterface`    | `ServerDashboard.handleBringUp`                  |
| `BringDownInterface`  | `ServerDashboard.confirmStop`                    |
| `RestartInterface`    | `ServerDashboard.confirmStop`                    |
| `RemovePeer`          | `ServerDashboard.handleRemovePeer`               |
| `AddPeer`             | `AddPeerModal.handleAdd`                         |
| `GenerateKeyPair`     | `AddPeerModal`, `InterfaceModal`                 |
| `CreateInterface`     | `InterfaceModal.handleCreate`                    |
| `EnableService`       | `ServerDashboard.handleEnableService`            |
| `DisableService`      | `ServerDashboard.handleDisableService`           |
| `UpdatePeerMeta`      | `EditPeerModal.handleSave`                       |
| `InstallWireGuard`    | `ServerDashboard.handleInstallWG`                |
| `CancelInstall`       | `ServerDashboard.handleCancelInstall`            |
