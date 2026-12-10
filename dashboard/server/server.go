// Package server is the dashboard's read-only network API: kiosks fetch the
// catalog and photos here and listen for changes. Nothing on the network can
// change the catalog; edits only happen in the dashboard window.
package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"openssc/catalog"
)

// Source is what the server reads; *store.Store implements it.
type Source interface {
	Catalog(onlyOnSale bool) (catalog.Catalog, error)
	Version() int64
	PhotoDir() string
}

// KeepAlive is how often an idle event stream gets a comment line, so
// proxies and dead connections are noticed.
var KeepAlive = 20 * time.Second

type Server struct {
	src  Source
	mu   sync.Mutex
	subs map[chan int64]struct{}
}

func New(src Source) *Server {
	return &Server{src: src, subs: map[chan int64]struct{}{}}
}

// Handler serves the catalog, the change stream and photos. Other paths are
// 404 and other methods 405.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+catalog.CatalogPath, s.serveCatalog)
	mux.HandleFunc("GET "+catalog.EventsPath, s.serveEvents)
	mux.Handle("GET "+catalog.MediaPrefix, catalog.PhotoHandler(s.src.PhotoDir()))
	return mux
}

func (s *Server) serveCatalog(w http.ResponseWriter, r *http.Request) {
	etag := `"` + strconv.FormatInt(s.src.Version(), 10) + `"`
	w.Header().Set("Cache-Control", "no-cache")
	if r.Header.Get("If-None-Match") == etag {
		w.Header().Set("ETag", etag)
		w.WriteHeader(http.StatusNotModified)
		return
	}
	cat, err := s.src.Catalog(true)
	if err != nil {
		log.Printf("server: catalog: %v", err)
		http.Error(w, "catalog unavailable", http.StatusInternalServerError)
		return
	}
	// Use the version actually read, in case a change landed in between.
	w.Header().Set("ETag", `"`+strconv.FormatInt(cat.Version, 10)+`"`)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cat)
}

func (s *Server) serveEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := make(chan int64, 1)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	// Send the current version first, so a reconnecting kiosk catches up.
	fmt.Fprintf(w, "event: version\ndata: %d\n\n", s.src.Version())
	flusher.Flush()

	tick := time.NewTicker(KeepAlive)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case v := <-ch:
			fmt.Fprintf(w, "event: version\ndata: %d\n\n", v)
		case <-tick.C:
			fmt.Fprint(w, ": keep-alive\n\n")
		}
		flusher.Flush()
	}
}

// Notify tells every connected kiosk about a new version. A slow subscriber
// only ever holds the latest version.
func (s *Server) Notify(version int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.subs {
		select {
		case <-ch: // drop the older pending version
		default:
		}
		ch <- version
	}
}

func (s *Server) subscribers() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.subs)
}

// Listen binds addr (e.g. ":7420") without serving yet, so a taken port is
// reported before the app carries on.
func Listen(addr string) (net.Listener, error) { return net.Listen("tcp", addr) }

// Serve serves the API on l until it is closed.
func (s *Server) Serve(l net.Listener) error {
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(l)
}

// LANAddresses lists the URLs kiosks can use to reach port: one per IPv4
// address on an interface that is up and not loopback, then localhost.
func LANAddresses(port int) []string {
	var out []string
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLinkLocalUnicast() {
				out = append(out, fmt.Sprintf("http://%s:%d", ipn.IP, port))
			}
		}
	}
	return append(out, fmt.Sprintf("http://localhost:%d", port))
}
