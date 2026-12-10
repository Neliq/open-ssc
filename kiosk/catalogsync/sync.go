// Package catalogsync keeps the kiosk's catalog in step with the dashboard:
// it starts from the copy saved on disk, fetches the current catalog and its
// photos, and refetches whenever the dashboard announces a change. When the
// dashboard is unreachable the kiosk carries on with what it has.
package catalogsync

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"openssc/catalog"
)

// Status is what the kiosk knows about its connection, for the screen.
type Status struct {
	Connected    bool   `json:"connected"`
	DashboardURL string `json:"dashboardUrl"`
	HasCatalog   bool   `json:"hasCatalog"`
}

type Syncer struct {
	client   *catalog.Client
	cacheDir string
	photoDir string
	apply    func(catalog.Catalog)
	status   func(Status)

	minBackoff, maxBackoff time.Duration

	mu      sync.Mutex
	etag    string
	version int64
	st      Status
}

// New syncs from the dashboard at baseURL into cacheDir. apply receives each
// new catalog once its photos are on disk; status receives connection changes.
func New(baseURL, cacheDir string, apply func(catalog.Catalog), status func(Status)) *Syncer {
	return &Syncer{
		client:     catalog.NewClient(baseURL, &http.Client{Transport: &http.Transport{ResponseHeaderTimeout: 15 * time.Second}}),
		cacheDir:   cacheDir,
		photoDir:   filepath.Join(cacheDir, "products"),
		apply:      apply,
		status:     status,
		minBackoff: time.Second,
		maxBackoff: 30 * time.Second,
		st:         Status{DashboardURL: baseURL},
	}
}

// PhotoHandler serves the cached photos to the kiosk's own screen.
func (s *Syncer) PhotoHandler() http.Handler { return catalog.PhotoHandler(s.photoDir) }

func (s *Syncer) setStatus(connected, hasCatalog bool) {
	s.mu.Lock()
	s.st.Connected, s.st.HasCatalog = connected, hasCatalog || s.st.HasCatalog
	st := s.st
	s.mu.Unlock()
	if s.status != nil {
		s.status(st)
	}
}

// Run syncs until ctx is cancelled.
func (s *Syncer) Run(ctx context.Context) {
	if c, ok := readCache(s.cacheDir); ok {
		s.etag, s.version = c.ETag, c.Catalog.Version
		// At start no basket exists, so photos the catalog no longer uses can go.
		prunePhotos(s.photoDir, c.Catalog)
		s.apply(c.Catalog)
		s.setStatus(false, true)
	} else {
		s.setStatus(false, false)
	}

	backoff := s.minBackoff
	for ctx.Err() == nil {
		err := s.session(ctx)
		if ctx.Err() != nil {
			return
		}
		s.setStatus(false, false)
		if err != nil {
			log.Printf("catalogsync: %v (retrying in %s)", err, backoff)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if err != nil {
			backoff = min(backoff*2, s.maxBackoff)
		} else {
			backoff = s.minBackoff // the stream just ended; reconnect promptly
		}
	}
}

// session subscribes to changes and syncs on each until the stream ends.
// The stream's first event is the current version, which triggers the
// initial fetch.
func (s *Syncer) session(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	versions, err := s.client.Watch(ctx)
	if err != nil {
		return err
	}
	for v := range versions {
		if v == s.version {
			s.setStatus(true, false)
			continue
		}
		if err := s.syncOnce(ctx); err != nil {
			return err
		}
	}
	return nil
}

// syncOnce fetches the catalog and, if it changed, downloads missing photos,
// saves it and applies it. Nothing is applied unless every photo is on disk.
func (s *Syncer) syncOnce(ctx context.Context) error {
	cat, etag, notModified, err := s.client.Fetch(ctx, s.etag)
	if err != nil {
		return err
	}
	if notModified {
		s.setStatus(true, false)
		return nil
	}
	if err := os.MkdirAll(s.photoDir, 0o755); err != nil {
		return err
	}
	for _, p := range cat.Products {
		name := photoName(p.Image)
		if name == "" {
			continue
		}
		path := filepath.Join(s.photoDir, name)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		data, err := s.client.FetchPhoto(ctx, p.Image)
		if err != nil {
			return err
		}
		if err := writeFile(path, data); err != nil {
			return err
		}
	}
	if err := writeCache(s.cacheDir, cat, etag); err != nil {
		return err
	}
	s.etag, s.version = etag, cat.Version
	s.apply(cat)
	s.setStatus(true, true)
	// No pruning here: a basket line can still show a photo the new catalog
	// dropped. Unused photos are removed at the next start instead.
	return nil
}

func writeFile(path string, data []byte) error {
	tmp := path + ".part"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
