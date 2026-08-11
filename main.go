package main

import (
	"embed"
	"log"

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

	trayMenu := application.NewMenu()
	trayMenu.Add("Show WireguardHub").OnClick(func(ctx *application.Context) {
		mainWindow.Show().Focus()
	})
	trayMenu.AddSeparator()
	trayMenu.Add("Quit").OnClick(func(ctx *application.Context) {
		app.Quit()
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("WireguardHub — click to show/hide")
	tray.SetMenu(trayMenu)
	tray.OnClick(func() {
		if mainWindow.IsVisible() {
			mainWindow.Hide()
		} else {
			mainWindow.Show().Focus()
		}
	})

	mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		mainWindow.Hide()
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
