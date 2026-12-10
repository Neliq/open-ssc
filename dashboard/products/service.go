// Package products is the dashboard's bound service: the screen manages the
// catalog through it, and it runs the read-only server kiosks sync from.
package products

import (
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"openssc/catalog"
	"openssc/dashboard/server"
	"openssc/dashboard/store"
)

// ProductsChanged is emitted with the new catalog version after every edit.
const ProductsChanged = "products:changed"

func init() {
	application.RegisterEvent[int64](ProductsChanged)
}

// ServerInfo tells the owner how kiosks reach this dashboard.
type ServerInfo struct {
	// Addresses kiosks can be configured with, most useful first.
	Addresses []string `json:"addresses"`
	Port      int      `json:"port"`
	// Error is set when the catalog server could not start (port taken).
	Error string `json:"error"`
}

type Service struct {
	store  *store.Store
	server *server.Server
	emit   func(name string, data any)

	mu   sync.Mutex
	info ServerInfo
}

// NewService manages st. Every committed change is pushed to connected
// kiosks and announced to the screen.
func NewService(st *store.Store) *Service {
	s := &Service{
		store:  st,
		server: server.New(st),
		emit: func(name string, data any) {
			if app := application.Get(); app != nil {
				app.Event.Emit(name, data)
			}
		},
	}
	st.OnChange(func(v int64) {
		s.server.Notify(v)
		if s.emit != nil {
			s.emit(ProductsChanged, v)
		}
	})
	return s
}

// Serve starts s's catalog server on port in the background. If the port is
// taken, ServerInfo reports it and the dashboard keeps working locally. It is
// a function, not a method, so the screen can't call it through the bindings.
func Serve(s *Service, port int) (stop func()) {
	l, err := server.Listen(fmt.Sprintf(":%d", port))
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.info = ServerInfo{Port: port, Error: fmt.Sprintf("Kiosks can't connect: port %d is already in use on this computer. Close the other program using it, or start the dashboard with OPEN_SSC_DASHBOARD_PORT set to another port.", port)}
		return func() {}
	}
	s.info = ServerInfo{Port: port, Addresses: server.LANAddresses(port)}
	go func() {
		if err := s.server.Serve(l); err != nil && !errors.Is(err, net.ErrClosed) {
			s.mu.Lock()
			s.info = ServerInfo{Port: port, Error: "The catalog server stopped: " + err.Error()}
			s.mu.Unlock()
		}
	}()
	return func() { l.Close() }
}

// ServerInfo says where kiosks can reach this dashboard, or why they can't.
func (s *Service) ServerInfo() ServerInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.info
}

// Categories lists all categories in display order.
func (s *Service) Categories() ([]catalog.Category, error) {
	cat, err := s.store.Catalog(false)
	return cat.Categories, err
}

// Products lists all products, including those not on sale.
func (s *Service) Products() ([]catalog.Product, error) {
	cat, err := s.store.Catalog(false)
	return cat.Products, err
}

// SaveProduct creates (empty ID) or updates a product. A validation error
// reads "field: message", so the form can show it next to the field.
func (s *Service) SaveProduct(p catalog.Product) (catalog.Product, error) {
	return s.store.SaveProduct(p)
}

// DeleteProduct removes a product from the catalog.
func (s *Service) DeleteProduct(id string) error { return s.store.DeleteProduct(id) }

// SetOnSale shows or hides a product on the kiosks.
func (s *Service) SetOnSale(id string, on bool) error { return s.store.SetOnSale(id, on) }

// UploadPhoto stores a cut-out photo and returns its Image path for the
// product form.
func (s *Service) UploadPhoto(data []byte) (string, error) { return s.store.PutPhoto(data) }

// ReorderCategories sets the order of every category in one change.
func (s *Service) ReorderCategories(ids []string) error { return s.store.ReorderCategories(ids) }

// SaveCategory creates (empty ID) or renames a category.
func (s *Service) SaveCategory(c catalog.Category) (catalog.Category, error) {
	return s.store.SaveCategory(c)
}

// DeleteCategory removes an empty category.
func (s *Service) DeleteCategory(id string) error { return s.store.DeleteCategory(id) }
