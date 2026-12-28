package main

import (
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"md-notes/internal/settings"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// The per-user MSI runs this step after installing the executable, before
	// either Wails or WebView2 can open the old profile.
	if runtime.GOOS == "windows" && len(os.Args) == 2 && os.Args[1] == "--init-user-data" {
		if err := settings.InitWindowsData(); err != nil {
			log.Fatal(err)
		}
		return
	}

	dirs, err := settings.DataDirs()
	if err != nil {
		log.Fatal(err)
	}
	store, err := settings.Open(dirs.Settings)
	if err != nil {
		log.Fatal(err)
	}

	quit := &quitGuard{}
	svc := newNotesService(store, quit)

	app := application.New(application.Options{
		Name:        "MD Notes",
		Description: "Markdown notes",
		Windows:     application.WindowsOptions{WebviewUserDataPath: dirs.WebView},
		Services:    []application.Service{application.NewService(svc)},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: svc.serveFiles,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		ShouldQuit: quit.allow,
	})
	// macOS needs a menu for copy, paste and quit to work. On Windows it would
	// only take up space and compete for the Alt key.
	if runtime.GOOS == "darwin" {
		app.Menu.Set(appMenu())
	}

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "MD Notes",
		Width:     1320,
		Height:    840,
		MinWidth:  820,
		MinHeight: 520,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 38,
			Backdrop:                application.MacBackdropNormal,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(250, 249, 245),
		URL:              "/",
	})
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !quit.allow() {
			e.Cancel()
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func appMenu() *application.Menu {
	menu := application.NewMenu()
	menu.AddRole(application.AppMenu)
	// Keep Hide in the menu, but let the webview handle Cmd+H for README.md.
	if hide := menu.FindByRole(application.Hide); hide != nil {
		hide.RemoveAccelerator()
	}
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.WindowMenu)
	return menu
}
