package products

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"

	"openssc/catalog"
	"openssc/dashboard/store"
)

func newTest(t *testing.T) *Service {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	s := NewService(st)
	s.emit = nil
	return s
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestServerInfoReportsBindError(t *testing.T) {
	s := newTest(t)
	busy, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port

	stop := Serve(s, port)
	defer stop()
	info := s.ServerInfo()
	if info.Error == "" || len(info.Addresses) != 0 || info.Port != port {
		t.Fatalf("info %+v, want a bind error and no addresses", info)
	}
}

func TestServeAnswersKiosks(t *testing.T) {
	s := newTest(t)
	port := freePort(t)
	stop := Serve(s, port)
	defer stop()
	info := s.ServerInfo()
	if info.Error != "" || len(info.Addresses) == 0 {
		t.Fatalf("info %+v", info)
	}
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d%s", port, catalog.CatalogPath))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestSaveProductReturnsFieldError(t *testing.T) {
	s := newTest(t)
	_, err := s.SaveProduct(catalog.Product{CategoryID: "bread", PriceCents: 100})
	if err == nil || !strings.HasPrefix(err.Error(), "name: ") {
		t.Fatalf("got %v, want an error starting with \"name: \"", err)
	}
}

func TestWritesEmitProductsChanged(t *testing.T) {
	s := newTest(t)
	var events []string
	s.emit = func(name string, _ any) { events = append(events, name) }
	if err := s.SetOnSale("donut", false); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0] != ProductsChanged {
		t.Fatalf("events %v", events)
	}
	all, _ := s.Products()
	found := false
	for _, p := range all {
		found = found || p.ID == "donut"
	}
	if !found {
		t.Fatal("dashboard list must include off-sale products")
	}
}
