package catalogsync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"openssc/catalog"
)

const cacheFile = "catalog.json"

type cached struct {
	ETag    string          `json:"etag"`
	Catalog catalog.Catalog `json:"catalog"`
}

func readCache(dir string) (cached, bool) {
	data, err := os.ReadFile(filepath.Join(dir, cacheFile))
	if err != nil {
		return cached{}, false
	}
	var c cached
	if err := json.Unmarshal(data, &c); err != nil || c.Catalog.Version == 0 {
		return cached{}, false
	}
	return c, true
}

// LoadCache returns the last catalog this kiosk saved. A missing, damaged or
// half-written file counts as no cache.
func LoadCache(dir string) (catalog.Catalog, bool) {
	c, ok := readCache(dir)
	return c.Catalog, ok
}

// writeCache saves the catalog atomically: a crash leaves the old file.
func writeCache(dir string, cat catalog.Catalog, etag string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(cached{ETag: etag, Catalog: cat})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".catalog-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, cacheFile))
}

// photoName is the file name of a product's Image, or "" if it is not a
// plain name under MediaPrefix.
func photoName(image string) string {
	name, ok := strings.CutPrefix(image, catalog.MediaPrefix)
	if !ok || name == "" || strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return ""
	}
	return name
}

// prunePhotos removes cached photos the catalog no longer uses.
func prunePhotos(photoDir string, cat catalog.Catalog) {
	keep := map[string]bool{}
	for _, p := range cat.Products {
		keep[photoName(p.Image)] = true
	}
	entries, _ := os.ReadDir(photoDir)
	for _, e := range entries {
		if !e.IsDir() && !keep[e.Name()] {
			os.Remove(filepath.Join(photoDir, e.Name()))
		}
	}
}
