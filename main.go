package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"time"

	"wireguardhub/internal/server"
	"wireguardhub/internal/wireguard"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/icon.png
var trayIcon []byte

func main() {
	// On Windows, check if we were invoked as a tunnel service
	// (/tunnelservice <confpath>). If so, run the tunnel service instead
	// of starting the Wails UI. This is how WireGuardTunnel$<name> services
	// work — the SCM starts our exe with this argument.
	if checkTunnelServiceArg() {
		return
	}

	serverSvc := server.NewService()
	wgSvc := wireguard.NewService(serverSvc)

	app := application.New(application.Options{
		Name:        "WireguardHub",
		Description: "Manage WireGuard servers over SSH",
		Services: []application.Service{
			application.NewService(serverSvc),
			application.NewService(wgSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "WireguardHub",
		Width:            1200,
		Height:           800,
		BackgroundColour: application.NewRGB(15, 17, 28),
		URL:              "/",
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("WireguardHub — click to show/hide")

	// Build the initial menu, then keep it fresh in the background.
	refreshTrayMenu(app, wgSvc, serverSvc, tray, mainWindow)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				refreshTrayMenu(app, wgSvc, serverSvc, tray, mainWindow)
			}
		}
	}()

	// Clicking the tray icon opens the dynamic menu (replaces the old
	// toggle-window behavior). The window can still be hidden via its close
	// button and shown via the menu's "Show WireguardHub" entry.
	tray.OnClick(func() {
		tray.ShowMenu()
	})

	mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		mainWindow.Hide()
	})

	err := app.Run()
	cancel()
	if err != nil {
		log.Fatal(err)
	}
}

// refreshTrayMenu rebuilds the system tray menu from the local machine's
// WireGuard interface state. When local sudo credentials are not configured,
// a minimal Show/Quit menu is shown. When configured, each local interface
// is listed with an online/offline indicator; selecting one shows the window
// and emits a `tray-select-interface` event so the frontend can focus that
// interface's card.
func refreshTrayMenu(
	app *application.App,
	wgSvc *wireguard.Service,
	serverSvc *server.Service,
	tray *application.SystemTray,
	mainWindow application.Window,
) {
	menu := application.NewMenu()

	// Determine whether local management is configured.
	cfg, err := serverSvc.GetLocalConfig()
	configured := err == nil && cfg.Configured

	if configured {
		menu.Add("WireGuard Interfaces").SetEnabled(false)

		ifaces, ifaceErr := wgSvc.GetLocalInterfaceSummary()
		if ifaceErr != nil || len(ifaces) == 0 {
			label := "No interfaces configured"
			if ifaceErr != nil {
				label = "Status unavailable"
			}
			menu.Add(label).SetEnabled(false)
		} else {
			for _, iface := range ifaces {
				name := iface.Name
				online := iface.Online

				// Submenu title shows the interface name + current state.
				stateLabel := "Online"
				dot := "●"
				if !online {
					stateLabel = "Offline"
					dot = "○"
				}
				sub := menu.AddSubmenu(fmt.Sprintf("%s  %s  (%s)", dot, name, stateLabel))

				// Connect / Disconnect actions. Only the applicable one is
				// enabled; clicking it toggles the interface and refreshes
				// the menu.
				connectItem := sub.Add("Connect")
				connectItem.SetEnabled(!online)
				connectItem.OnClick(func(ctx *application.Context) {
					go func() {
						_, _ = wgSvc.BringUpInterface(server.LocalServerID, name)
						refreshTrayMenu(app, wgSvc, serverSvc, tray, mainWindow)
					}()
				})

				disconnectItem := sub.Add("Disconnect")
				disconnectItem.SetEnabled(online)
				disconnectItem.OnClick(func(ctx *application.Context) {
					go func() {
						_, _ = wgSvc.BringDownInterface(server.LocalServerID, name)
						refreshTrayMenu(app, wgSvc, serverSvc, tray, mainWindow)
					}()
				})
			}
		}
		menu.AddSeparator()
	}

	menu.Add("Show WireguardHub").OnClick(func(ctx *application.Context) {
		mainWindow.Show().Focus()
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(ctx *application.Context) {
		app.Quit()
	})

	tray.SetMenu(menu)
}
