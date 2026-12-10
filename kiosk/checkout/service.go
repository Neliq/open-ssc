// Package checkout holds the self-service checkout state: the catalog and the
// current customer's basket. The Go side owns the basket so that every input
// (a tap on the screen, a camera scan) changes the same state.
// The catalog comes from the control dashboard through catalogsync.
package checkout

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"openssc/catalog"
	"openssc/kiosk/catalogsync"
)

// Events the screen listens to, so it also updates when a change came from
// somewhere else (a scanner, the dashboard).
const (
	BasketChanged  = "basket:changed"
	CatalogChanged = "catalog:changed"
	SyncStatus     = "sync:status"
	// ScanResultEvent tells the screen what a camera scan did.
	ScanResultEvent = "scan:result"
)

func init() {
	application.RegisterEvent[Basket](BasketChanged)
	application.RegisterEvent[CatalogView](CatalogChanged)
	application.RegisterEvent[catalogsync.Status](SyncStatus)
	application.RegisterEvent[ScanResult](ScanResultEvent)
}

// MaxQuantity caps one line; a kiosk tap should never order 300 croissants.
const MaxQuantity = 99

var (
	ErrUnknownProduct = errors.New("we don't sell that item here")
	ErrUnknownBarcode = errors.New("that barcode isn't in our catalog")
	ErrNotAvailable   = errors.New("that item isn't available right now")
	ErrEmptyBasket    = errors.New("your basket is empty")
)

// CatalogView is what the catalog screen shows.
type CatalogView struct {
	Categories []catalog.Category `json:"categories"`
	Products   []catalog.Product  `json:"products"`
}

// Line is one product in the basket. Product is a snapshot taken when the
// item was first added: the customer pays the price they saw, even if the
// dashboard changes it mid-purchase.
type Line struct {
	Product    catalog.Product `json:"product"`
	Quantity   int             `json:"quantity"`
	TotalCents int64           `json:"totalCents"`
}

// Basket is the current customer's order, ready to render.
type Basket struct {
	Lines      []Line `json:"lines"`
	ItemCount  int    `json:"itemCount"`
	TotalCents int64  `json:"totalCents"`
}

// Receipt is what the customer gets after paying.
type Receipt struct {
	Number string    `json:"number"`
	PaidAt time.Time `json:"paidAt"`
	Basket Basket    `json:"basket"`
}

// ScanResult is what one scan did: the product it added, or why it added
// nothing.
type ScanResult struct {
	Barcode     string `json:"barcode"`
	ProductID   string `json:"productId,omitempty"`
	ProductName string `json:"productName,omitempty"`
	Error       string `json:"error,omitempty"`
}

// Service is bound to the frontend through Wails.
type Service struct {
	mu         sync.Mutex
	categories []catalog.Category
	order      []catalog.Product
	products   map[string]catalog.Product // on sale now, by ID
	// known holds every product this kiosk has seen since it started, so an
	// item that left the catalog reads as "not available", not "unknown".
	known    map[string]catalog.Product
	basket   []Line // in the order items were first added
	receipts int
	status   catalogsync.Status
	// paused is set while the screen is taking payment or thanking the
	// customer; scans then do nothing.
	paused bool
	emit   func(name string, data any)
}

// NewService returns a checkout with no catalog yet; SetCatalog fills it.
func NewService() *Service {
	return &Service{
		categories: []catalog.Category{},
		order:      []catalog.Product{},
		products:   map[string]catalog.Product{},
		known:      map[string]catalog.Product{},
		emit: func(name string, data any) {
			if app := application.Get(); app != nil {
				app.Event.Emit(name, data)
			}
		},
	}
}

func (s *Service) send(name string, data any) {
	if s.emit != nil {
		s.emit(name, data)
	}
}

// SetCatalog replaces the catalog. Lines already in the basket keep their
// snapshot.
func (s *Service) SetCatalog(c catalog.Catalog) {
	s.mu.Lock()
	s.categories = slices.Clone(c.Categories)
	s.order = slices.Clone(c.Products)
	s.products = make(map[string]catalog.Product, len(c.Products))
	for _, p := range c.Products {
		s.products[p.ID] = p
		s.known[p.ID] = p
	}
	s.status.HasCatalog = true
	view := CatalogView{Categories: slices.Clone(s.categories), Products: slices.Clone(s.order)}
	st := s.status
	s.mu.Unlock()
	s.send(CatalogChanged, view)
	s.send(SyncStatus, st)
}

// SetStatus records the dashboard connection state for the screen.
func (s *Service) SetStatus(st catalogsync.Status) {
	s.mu.Lock()
	st.HasCatalog = st.HasCatalog || s.status.HasCatalog
	s.status = st
	s.mu.Unlock()
	s.send(SyncStatus, st)
}

// Status is the dashboard connection state.
func (s *Service) Status() catalogsync.Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Categories lists the catalog sections in display order.
func (s *Service) Categories() []catalog.Category {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.categories)
}

// Products lists every product on sale, in display order.
func (s *Service) Products() []catalog.Product {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.order)
}

// Basket returns the current basket.
func (s *Service) Basket() Basket {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshot()
}

// Add puts one more of the product in the basket.
func (s *Service) Add(productID string) (Basket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.addLocked(productID); err != nil {
		return s.snapshot(), err
	}
	return s.changed(), nil
}

// addLocked adds one of the product. Call with s.mu held.
func (s *Service) addLocked(productID string) error {
	p, ok := s.products[productID]
	if !ok {
		if _, seen := s.known[productID]; seen {
			return ErrNotAvailable
		}
		return ErrUnknownProduct
	}
	i := s.index(productID)
	if i < 0 {
		s.basket = append(s.basket, Line{Product: p, Quantity: 1})
	} else if s.basket[i].Quantity < MaxQuantity {
		s.basket[i].Quantity++
	}
	return nil
}

// AddByBarcode adds the product with the given barcode.
func (s *Service) AddByBarcode(barcode string) (Basket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.byBarcode(barcode)
	if !ok {
		return s.snapshot(), ErrUnknownBarcode
	}
	if err := s.addLocked(p.ID); err != nil {
		return s.snapshot(), err
	}
	return s.changed(), nil
}

// byBarcode finds a product by barcode: one on sale first, in catalog order,
// then one this kiosk saw earlier (so it reads as "not available"). Call with
// s.mu held.
func (s *Service) byBarcode(barcode string) (catalog.Product, bool) {
	if barcode == "" {
		return catalog.Product{}, false
	}
	for _, p := range s.order {
		if p.Barcode == barcode {
			return p, true
		}
	}
	for _, p := range s.known {
		if p.Barcode == barcode {
			return p, true
		}
	}
	return catalog.Product{}, false
}

// Scan is what the camera calls for each barcode held up to it: it adds the
// product and announces the result to the screen. It does nothing while
// scanning is paused or before the first catalog arrives. The check, the
// lookup and the add happen under one lock, so a scan can't slip in after
// the screen paused scanning for payment.
func (s *Service) Scan(barcode string) {
	s.mu.Lock()
	if s.paused || !s.status.HasCatalog {
		s.mu.Unlock()
		return
	}
	res := ScanResult{Barcode: barcode}
	var basket *Basket
	if p, ok := s.byBarcode(barcode); !ok {
		res.Error = ErrUnknownBarcode.Error()
	} else if err := s.addLocked(p.ID); err != nil {
		res.Error = err.Error()
	} else {
		res.ProductID, res.ProductName = p.ID, p.Name
		b := s.snapshot()
		basket = &b
	}
	s.mu.Unlock()
	if basket != nil {
		s.send(BasketChanged, *basket)
	}
	s.send(ScanResultEvent, res)
}

// SetScanning turns camera scans on or off. The screen turns them off while
// it takes payment and shows the receipt, so the basket can't change under
// the customer.
func (s *Service) SetScanning(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paused = !on
}

// SetQuantity sets a line's quantity; zero or less removes the line. It works
// on lines whose product has since left the catalog, so the customer can
// still change or remove them.
func (s *Service) SetQuantity(productID string, quantity int) (Basket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(productID)
	switch {
	case i >= 0 && quantity <= 0:
		s.basket = slices.Delete(s.basket, i, i+1)
	case i >= 0:
		s.basket[i].Quantity = min(quantity, MaxQuantity)
	case quantity <= 0:
		// nothing to remove
	default:
		p, ok := s.products[productID]
		if !ok {
			if _, seen := s.known[productID]; seen {
				return s.snapshot(), ErrNotAvailable
			}
			return s.snapshot(), ErrUnknownProduct
		}
		s.basket = append(s.basket, Line{Product: p, Quantity: min(quantity, MaxQuantity)})
	}
	return s.changed(), nil
}

// Remove takes the product out of the basket.
func (s *Service) Remove(productID string) (Basket, error) {
	return s.SetQuantity(productID, 0)
}

// Clear empties the basket, for "Start over" or a timed-out session.
func (s *Service) Clear() Basket {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.basket = nil
	return s.changed()
}

// Pay settles the basket and starts a fresh one. Payment is simulated: there is
// no payment terminal yet, so this always succeeds for a non-empty basket.
func (s *Service) Pay() (Receipt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.snapshot()
	if b.ItemCount == 0 {
		return Receipt{}, ErrEmptyBasket
	}
	s.receipts++
	r := Receipt{
		Number: fmt.Sprintf("%04d", s.receipts),
		PaidAt: time.Now(),
		Basket: b,
	}
	s.basket = nil
	s.changed()
	return r, nil
}

func (s *Service) index(productID string) int {
	return slices.IndexFunc(s.basket, func(l Line) bool { return l.Product.ID == productID })
}

// changed snapshots the basket and announces it. Call with s.mu held.
func (s *Service) changed() Basket {
	b := s.snapshot()
	s.send(BasketChanged, b)
	return b
}

// snapshot builds the renderable basket. Call with s.mu held.
func (s *Service) snapshot() Basket {
	b := Basket{Lines: make([]Line, 0, len(s.basket))}
	for _, l := range s.basket {
		l.TotalCents = l.Product.PriceCents * int64(l.Quantity)
		b.Lines = append(b.Lines, l)
		b.ItemCount += l.Quantity
		b.TotalCents += l.TotalCents
	}
	return b
}
