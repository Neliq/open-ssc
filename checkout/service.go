// Package checkout holds the self-service checkout state: the catalog and the
// current customer's basket. The Go side owns the basket so that every input
// (a tap on the screen today, a barcode scanner later) changes the same state.
package checkout

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// BasketChanged is emitted with the new basket whenever it changes, so the
// screen also updates when the change came from somewhere else (a scanner).
const BasketChanged = "basket:changed"

func init() {
	application.RegisterEvent[Basket](BasketChanged)
}

// MaxQuantity caps one line; a kiosk tap should never order 300 croissants.
const MaxQuantity = 99

var (
	ErrUnknownProduct = errors.New("we don't sell that item here")
	ErrUnknownBarcode = errors.New("that barcode isn't in our catalog")
	ErrEmptyBasket    = errors.New("your basket is empty")
)

// Line is one product in the basket.
type Line struct {
	Product    Product `json:"product"`
	Quantity   int     `json:"quantity"`
	TotalCents int64   `json:"totalCents"`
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

type entry struct {
	productID string
	quantity  int
}

// Service is bound to the frontend through Wails.
type Service struct {
	mu         sync.Mutex
	categories []Category
	products   map[string]Product
	order      []Product
	basket     []entry // in the order items were first added
	receipts   int
	emit       func(Basket)
}

// NewService returns a checkout loaded with the sample bakery catalog.
func NewService() *Service {
	s := &Service{
		categories: sampleCategories,
		products:   make(map[string]Product, len(sampleProducts)),
		order:      sampleProducts,
		emit: func(b Basket) {
			if app := application.Get(); app != nil {
				app.Event.Emit(BasketChanged, b)
			}
		},
	}
	for _, p := range sampleProducts {
		s.products[p.ID] = p
	}
	return s
}

// Categories lists the catalog sections in display order.
func (s *Service) Categories() []Category {
	return slices.Clone(s.categories)
}

// Products lists every product in display order.
func (s *Service) Products() []Product {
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
	if _, ok := s.products[productID]; !ok {
		return s.snapshot(), ErrUnknownProduct
	}
	i := s.index(productID)
	if i < 0 {
		s.basket = append(s.basket, entry{productID: productID, quantity: 1})
	} else if s.basket[i].quantity < MaxQuantity {
		s.basket[i].quantity++
	}
	return s.changed(), nil
}

// AddByBarcode adds the product with the given barcode. Scanning will call this.
func (s *Service) AddByBarcode(barcode string) (Basket, error) {
	s.mu.Lock()
	var id string
	for _, p := range s.order {
		if p.Barcode == barcode {
			id = p.ID
			break
		}
	}
	s.mu.Unlock()
	if id == "" {
		return s.Basket(), ErrUnknownBarcode
	}
	return s.Add(id)
}

// SetQuantity sets a line's quantity; zero or less removes the line.
func (s *Service) SetQuantity(productID string, quantity int) (Basket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.products[productID]; !ok {
		return s.snapshot(), ErrUnknownProduct
	}
	i := s.index(productID)
	switch {
	case quantity <= 0:
		if i >= 0 {
			s.basket = slices.Delete(s.basket, i, i+1)
		}
	case i < 0:
		s.basket = append(s.basket, entry{productID: productID, quantity: min(quantity, MaxQuantity)})
	default:
		s.basket[i].quantity = min(quantity, MaxQuantity)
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
	return slices.IndexFunc(s.basket, func(e entry) bool { return e.productID == productID })
}

// changed snapshots the basket and announces it. Call with s.mu held.
func (s *Service) changed() Basket {
	b := s.snapshot()
	if s.emit != nil {
		s.emit(b)
	}
	return b
}

// snapshot builds the renderable basket. Call with s.mu held.
func (s *Service) snapshot() Basket {
	b := Basket{Lines: make([]Line, 0, len(s.basket))}
	for _, e := range s.basket {
		p := s.products[e.productID]
		line := Line{Product: p, Quantity: e.quantity, TotalCents: p.PriceCents * int64(e.quantity)}
		b.Lines = append(b.Lines, line)
		b.ItemCount += e.quantity
		b.TotalCents += line.TotalCents
	}
	return b
}
