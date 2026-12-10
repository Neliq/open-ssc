package catalogsync

import (
	"context"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"openssc/catalog"
	"openssc/dashboard/server"
)

// dash is a fake dashboard: the real server package over an in-memory catalog.
type dash struct {
	mu       sync.Mutex
	cat      catalog.Catalog
	photoDir string
}

func (d *dash) Catalog(bool) (catalog.Catalog, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.cat, nil
}
func (d *dash) Version() int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.cat.Version
}
func (d *dash) PhotoDir() string { return d.photoDir }
func (d *dash) set(c catalog.Catalog) {
	d.mu.Lock()
	d.cat = c
	d.mu.Unlock()
}

func catalogV(v int64, photo string) catalog.Catalog {
	return catalog.Catalog{
		Version:    v,
		Categories: []catalog.Category{{ID: "bread", Name: "Bread"}},
		Products:   []catalog.Product{{ID: "loaf", Name: "Loaf", CategoryID: "bread", PriceCents: 100 * v, Image: catalog.MediaPrefix + photo, OnSale: true}},
	}
}

func newDash(t *testing.T, c catalog.Catalog) (*dash, *server.Server, *httptest.Server) {
	t.Helper()
	d := &dash{cat: c, photoDir: t.TempDir()}
	os.WriteFile(filepath.Join(d.photoDir, "a.webp"), []byte("photo-a"), 0o644)
	os.WriteFile(filepath.Join(d.photoDir, "b.webp"), []byte("photo-b"), 0o644)
	srv := server.New(d)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return d, srv, ts
}

// recorder collects what the syncer applies and reports.
type recorder struct {
	applied chan catalog.Catalog
	mu      sync.Mutex
	last    Status
}

func newRecorder() *recorder                { return &recorder{applied: make(chan catalog.Catalog, 16)} }
func (r *recorder) apply(c catalog.Catalog) { r.applied <- c }
func (r *recorder) status(s Status) {
	r.mu.Lock()
	r.last = s
	r.mu.Unlock()
}
func (r *recorder) lastStatus() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.last
}

func (r *recorder) next(t *testing.T) catalog.Catalog {
	t.Helper()
	select {
	case c := <-r.applied:
		return c
	case <-time.After(3 * time.Second):
		t.Fatal("nothing applied")
		return catalog.Catalog{}
	}
}

func (r *recorder) none(t *testing.T, within time.Duration) {
	t.Helper()
	select {
	case c := <-r.applied:
		t.Fatalf("unexpected apply of version %d", c.Version)
	case <-time.After(within):
	}
}

func run(t *testing.T, s *Syncer) {
	t.Helper()
	s.minBackoff, s.maxBackoff = 10*time.Millisecond, 50*time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
}

func TestSyncAppliesCacheThenRemote(t *testing.T) {
	cache := t.TempDir()
	if err := writeCache(cache, catalogV(1, "a.webp"), `"1"`); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(cache, "products"), 0o755)
	os.WriteFile(filepath.Join(cache, "products", "a.webp"), []byte("photo-a"), 0o644)
	_, _, ts := newDash(t, catalogV(2, "b.webp"))
	rec := newRecorder()
	run(t, New(ts.URL, cache, rec.apply, rec.status))

	if c := rec.next(t); c.Version != 1 {
		t.Fatalf("first apply version %d, want cached 1", c.Version)
	}
	if c := rec.next(t); c.Version != 2 || c.Products[0].PriceCents != 200 {
		t.Fatalf("second apply %+v, want remote version 2", c)
	}
	if got, ok := LoadCache(cache); !ok || got.Version != 2 {
		t.Fatalf("cache now %d %v, want 2", got.Version, ok)
	}
	if b, _ := os.ReadFile(filepath.Join(cache, "products", "b.webp")); string(b) != "photo-b" {
		t.Fatalf("photo not cached: %q", b)
	}
	// a.webp may still be on a basket line from the cached catalog: it stays
	// until the next start, when no basket exists yet.
	if _, err := os.Stat(filepath.Join(cache, "products", "a.webp")); err != nil {
		t.Fatalf("replaced photo a.webp pruned while running: %v", err)
	}
	if st := rec.lastStatus(); !st.Connected || !st.HasCatalog || st.DashboardURL != ts.URL {
		t.Fatalf("status %+v", st)
	}
}

func TestSyncKeepsOldCatalogWhenPhotoFails(t *testing.T) {
	cache := t.TempDir()
	writeCache(cache, catalogV(1, "a.webp"), `"1"`)
	os.MkdirAll(filepath.Join(cache, "products"), 0o755)
	os.WriteFile(filepath.Join(cache, "products", "a.webp"), []byte("photo-a"), 0o644)
	_, _, ts := newDash(t, catalogV(2, "missing.webp"))
	rec := newRecorder()
	run(t, New(ts.URL, cache, rec.apply, rec.status))

	if c := rec.next(t); c.Version != 1 {
		t.Fatalf("version %d", c.Version)
	}
	rec.none(t, 300*time.Millisecond)
	if got, _ := LoadCache(cache); got.Version != 1 {
		t.Fatalf("cache replaced with version %d despite missing photo", got.Version)
	}
}

func TestSyncRefetchesOnEvent(t *testing.T) {
	d, srv, ts := newDash(t, catalogV(2, "a.webp"))
	rec := newRecorder()
	run(t, New(ts.URL, t.TempDir(), rec.apply, rec.status))
	if c := rec.next(t); c.Version != 2 {
		t.Fatalf("version %d", c.Version)
	}
	d.set(catalogV(3, "b.webp"))
	srv.Notify(3)
	if c := rec.next(t); c.Version != 3 {
		t.Fatalf("after event got version %d, want 3", c.Version)
	}
}

func TestSyncOfflineUsesCache(t *testing.T) {
	cache := t.TempDir()
	writeCache(cache, catalogV(5, "a.webp"), `"5"`)
	ts := httptest.NewServer(nil)
	url := ts.URL
	ts.Close() // nothing listens there now
	rec := newRecorder()
	run(t, New(url, cache, rec.apply, rec.status))

	if c := rec.next(t); c.Version != 5 {
		t.Fatalf("version %d", c.Version)
	}
	rec.none(t, 200*time.Millisecond)
	if st := rec.lastStatus(); st.Connected || !st.HasCatalog {
		t.Fatalf("status %+v, want disconnected with a catalog", st)
	}
}

func TestSyncStartsEmptyThenLoads(t *testing.T) {
	// Dashboard not running yet: no apply, status says no catalog.
	d := &dash{cat: catalogV(1, "a.webp"), photoDir: t.TempDir()}
	os.WriteFile(filepath.Join(d.photoDir, "a.webp"), []byte("photo-a"), 0o644)
	srv := server.New(d)
	ts := httptest.NewUnstartedServer(srv.Handler())
	ts.Start()
	url := ts.URL
	ts.Close()

	// Registered before run, so the syncer stops before this server closes.
	ts2 := httptest.NewUnstartedServer(srv.Handler())
	t.Cleanup(ts2.Close)

	rec := newRecorder()
	s := New(url, t.TempDir(), rec.apply, rec.status)
	run(t, s)
	rec.none(t, 150*time.Millisecond)
	if st := rec.lastStatus(); st.HasCatalog || st.Connected {
		t.Fatalf("status %+v", st)
	}

	// The dashboard comes up at the same address.
	l, err := listenOn(url)
	if err != nil {
		t.Skipf("could not reuse port: %v", err)
	}
	ts2.Listener.Close()
	ts2.Listener = l
	ts2.Start()
	if c := rec.next(t); c.Version != 1 {
		t.Fatalf("version %d", c.Version)
	}
}

func TestLoadCacheIgnoresCorruptFile(t *testing.T) {
	cache := t.TempDir()
	os.WriteFile(filepath.Join(cache, cacheFile), []byte(`{"etag":"\"1\"","catalog":{"version":`), 0o644)
	if _, ok := LoadCache(cache); ok {
		t.Fatal("corrupt cache accepted")
	}
	if _, ok := LoadCache(filepath.Join(cache, "nope")); ok {
		t.Fatal("missing cache accepted")
	}
}

func TestDashboardURLPrecedence(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv(EnvDashboardURL, "")
	if got := DashboardURL(); got != "http://localhost:7420" {
		t.Fatalf("default %q", got)
	}
	os.MkdirAll(filepath.Join(cfg, "open-ssc"), 0o755)
	os.WriteFile(filepath.Join(cfg, "open-ssc", "kiosk.json"), []byte(`{"dashboardUrl": "http://10.0.0.5:7420/"}`), 0o644)
	if got := DashboardURL(); got != "http://10.0.0.5:7420" {
		t.Fatalf("config file %q", got)
	}
	t.Setenv(EnvDashboardURL, "http://192.168.1.20:7420")
	if got := DashboardURL(); got != "http://192.168.1.20:7420" {
		t.Fatalf("env %q", got)
	}
}

// listenOn binds the host:port of a URL that a closed test server used.
func listenOn(url string) (net.Listener, error) {
	return net.Listen("tcp", strings.TrimPrefix(url, "http://"))
}

func TestReplacedPhotoPrunedOnNextStart(t *testing.T) {
	cache := t.TempDir()
	writeCache(cache, catalogV(2, "b.webp"), `"2"`)
	os.MkdirAll(filepath.Join(cache, "products"), 0o755)
	os.WriteFile(filepath.Join(cache, "products", "a.webp"), []byte("photo-a"), 0o644)
	os.WriteFile(filepath.Join(cache, "products", "b.webp"), []byte("photo-b"), 0o644)
	rec := newRecorder()
	// No dashboard: only the start-up path runs.
	run(t, New("http://127.0.0.1:1", cache, rec.apply, rec.status))
	rec.next(t)
	if _, err := os.Stat(filepath.Join(cache, "products", "a.webp")); !os.IsNotExist(err) {
		t.Fatalf("unused a.webp should be pruned at start, stat err %v", err)
	}
	if _, err := os.Stat(filepath.Join(cache, "products", "b.webp")); err != nil {
		t.Fatalf("b.webp in use was removed: %v", err)
	}
}
