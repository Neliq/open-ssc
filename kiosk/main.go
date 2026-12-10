package main

import (
	"context"
	"embed"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"openssc/catalog"
	"openssc/kiosk/catalogsync"
	"openssc/kiosk/checkout"
	"openssc/kiosk/scanner"
)

// The Next.js static export (frontend/dist) is embedded into the binary.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// On a Raspberry Pi the session preloads libcamera's V4L2 layer so the
	// scanner can open a camera module as /dev/video0. It is loaded into this
	// process now; WebKit's helper processes have no use for it.
	os.Unsetenv("LD_PRELOAD")

	cacheDir, err := catalogsync.CacheDir()
	if err != nil {
		log.Fatal(err)
	}
	checkoutService := checkout.NewService()
	syncer := catalogsync.New(catalogsync.DashboardURL(), cacheDir, checkoutService.SetCatalog, checkoutService.SetStatus)

	app := application.New(application.Options{
		Name:        "Open SSC",
		Description: "Self-service checkout for a bakery",
		Services: []application.Service{
			application.NewService(checkoutService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
			// Product photos come from the kiosk's cached copy of the catalog,
			// so the screen works without the dashboard.
			Middleware: func(next http.Handler) http.Handler {
				photos := syncer.PhotoHandler()
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if strings.HasPrefix(r.URL.Path, catalog.MediaPrefix) {
						photos.ServeHTTP(w, r)
						return
					}
					next.ServeHTTP(w, r)
				})
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Open SSC",
		// No minimum size: tiling window managers crop a window that asks for
		// more room than its tile, and the kiosk itself runs full-screen.
		Width:  1280,
		Height: 800,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(30, 30, 46), // Catppuccin Mocha base
		URL:              "/",
	})

	ctx, stopSync := context.WithCancel(context.Background())
	defer stopSync()
	go syncer.Run(ctx)
	// The webcam scans in the background; nothing of the video is shown.
	go scanner.Run(ctx, scanner.Device(), checkoutService.Scan)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
