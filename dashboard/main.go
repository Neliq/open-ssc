package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"openssc/catalog"
	"openssc/dashboard/products"
	"openssc/dashboard/store"
)

// The Next.js static export (frontend/dist) is embedded into the binary.
//
//go:embed all:frontend/dist
var assets embed.FS

// dataDir is where the catalog database and photos live: OPEN_SSC_DATA_DIR,
// else $XDG_DATA_HOME/open-ssc (~/.local/share/open-ssc on Linux), else the
// platform's per-user config directory.
func dataDir() (string, error) {
	if d := os.Getenv("OPEN_SSC_DATA_DIR"); d != "" {
		return d, nil
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "open-ssc"), nil
	}
	if runtime.GOOS == "linux" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share", "open-ssc"), nil
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "open-ssc"), nil
}

func port() int {
	if p, err := strconv.Atoi(os.Getenv("OPEN_SSC_DASHBOARD_PORT")); err == nil && p > 0 && p < 65536 {
		return p
	}
	return catalog.DefaultPort
}

func main() {
	// Set once the store is open; requests only arrive after app.Run.
	var photos http.Handler

	// Created first, so a second launch focuses this window and exits before
	// it touches the database or the catalog port.
	var window *application.WebviewWindow
	app := application.New(application.Options{
		Name:        "Open SSC Dashboard",
		Description: "Manage the products Open SSC kiosks sell",
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "dev.openssc.dashboard",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if window != nil {
					window.Restore()
					window.Focus()
				}
			},
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
			// The window shows product photos straight from the store.
			Middleware: func(next http.Handler) http.Handler {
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

	dir, err := dataDir()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	photos = catalog.PhotoHandler(st.PhotoDir())

	svc := products.NewService(st)
	app.RegisterService(application.NewService(svc))
	stopServer := products.Serve(svc, port())
	defer stopServer()

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Open SSC Dashboard",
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

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
