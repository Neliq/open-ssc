package catalogsync

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"openssc/catalog"
)

// EnvDashboardURL overrides where the kiosk looks for the dashboard.
const EnvDashboardURL = "OPEN_SSC_DASHBOARD_URL"

// DashboardURL is the dashboard address: the OPEN_SSC_DASHBOARD_URL
// environment variable, else dashboardUrl in the kiosk config file
// (<config dir>/open-ssc/kiosk.json), else localhost on the default port.
func DashboardURL() string {
	if u := strings.TrimSpace(os.Getenv(EnvDashboardURL)); u != "" {
		return strings.TrimRight(u, "/")
	}
	if dir, err := os.UserConfigDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(dir, "open-ssc", "kiosk.json")); err == nil {
			var cfg struct {
				DashboardURL string `json:"dashboardUrl"`
			}
			if json.Unmarshal(data, &cfg) == nil && strings.TrimSpace(cfg.DashboardURL) != "" {
				return strings.TrimRight(strings.TrimSpace(cfg.DashboardURL), "/")
			}
		}
	}
	return fmt.Sprintf("http://localhost:%d", catalog.DefaultPort)
}

// CacheDir is where the kiosk keeps its copy of the catalog and photos.
func CacheDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "open-ssc"), nil
}
