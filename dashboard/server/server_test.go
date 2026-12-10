package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"openssc/catalog"
)

type fakeSource struct {
	cat      catalog.Catalog
	photoDir string
}

func (f *fakeSource) Catalog(onlyOnSale bool) (catalog.Catalog, error) {
	if !onlyOnSale {
		panic("kiosks must only get on-sale products")
	}
	return f.cat, nil
}
func (f *fakeSource) Version() int64   { return f.cat.Version }
func (f *fakeSource) PhotoDir() string { return f.photoDir }

func newTest(t *testing.T) (*Server, *httptest.Server, *fakeSource) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "abc.webp"), []byte("RIFFxxxxWEBP"), 0o644)
	os.WriteFile(filepath.Join(filepath.Dir(dir), "secret.db"), []byte("secret"), 0o644)
	src := &fakeSource{cat: catalog.Catalog{Version: 4, Products: []catalog.Product{{ID: "donut", OnSale: true}}}, photoDir: dir}
	s := New(src)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return s, ts, src
}

func TestCatalogJSON(t *testing.T) {
	_, ts, _ := newTest(t)
	resp, err := http.Get(ts.URL + catalog.CatalogPath)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got catalog.Catalog
	json.NewDecoder(resp.Body).Decode(&got)
	if resp.StatusCode != 200 || resp.Header.Get("ETag") != `"4"` || got.Version != 4 || len(got.Products) != 1 {
		t.Fatalf("status %d etag %q catalog %+v", resp.StatusCode, resp.Header.Get("ETag"), got)
	}
}

func TestCatalogNotModified(t *testing.T) {
	_, ts, _ := newTest(t)
	req, _ := http.NewRequest(http.MethodGet, ts.URL+catalog.CatalogPath, nil)
	req.Header.Set("If-None-Match", `"4"`)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("status %d, want 304", resp.StatusCode)
	}
}

func TestEventsStream(t *testing.T) {
	s, ts, _ := newTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+catalog.EventsPath, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content type %q", ct)
	}
	// Wait until the subscription is registered, then notify.
	for s.subscribers() == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	s.Notify(9)
	sc := bufio.NewScanner(resp.Body)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
		if sc.Text() == "data: 9" {
			if lines[len(lines)-2] != "event: version" {
				t.Fatalf("lines %q", lines)
			}
			return
		}
	}
	t.Fatalf("no version event; got %q", lines)
}

func TestMediaServesPhotoAndRejectsTraversal(t *testing.T) {
	_, ts, _ := newTest(t)
	resp, err := http.Get(ts.URL + catalog.MediaPrefix + "abc.webp")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("photo: status %d cache %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	for _, p := range []string{"../secret.db", "..%2fsecret.db", "missing.webp", ""} {
		resp, err := http.Get(ts.URL + catalog.MediaPrefix + p)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%q: status %d, want 404", p, resp.StatusCode)
		}
	}
}

func TestWritesRejected(t *testing.T) {
	_, ts, _ := newTest(t)
	resp, err := http.Post(ts.URL+catalog.CatalogPath, "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST status %d, want 405", resp.StatusCode)
	}
	resp, _ = http.Get(ts.URL + "/admin")
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown path status %d", resp.StatusCode)
	}
}

func TestLANAddressesEndsWithLocalhost(t *testing.T) {
	addrs := LANAddresses(7420)
	if len(addrs) == 0 || addrs[len(addrs)-1] != "http://localhost:7420" {
		t.Fatalf("addresses %q", addrs)
	}
}
