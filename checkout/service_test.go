package checkout

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newTestService() *Service {
	s := NewService()
	s.emit = nil
	return s
}

func TestBasketTotals(t *testing.T) {
	s := newTestService()
	s.Add("croissant")         // 3.25
	s.Add("croissant")         // 3.25
	b, _ := s.Add("sourdough") // 6.50

	if b.ItemCount != 3 || b.TotalCents != 1300 {
		t.Fatalf("got %d items, %d cents; want 3 items, 1300 cents", b.ItemCount, b.TotalCents)
	}
	if b.Lines[0].Product.ID != "croissant" || b.Lines[0].Quantity != 2 || b.Lines[0].TotalCents != 650 {
		t.Fatalf("first line = %+v", b.Lines[0])
	}
}

func TestQuantityEdits(t *testing.T) {
	s := newTestService()
	s.Add("donut")
	b, _ := s.SetQuantity("donut", 500)
	if b.Lines[0].Quantity != MaxQuantity {
		t.Fatalf("quantity not capped: %d", b.Lines[0].Quantity)
	}
	b, _ = s.SetQuantity("donut", 0)
	if len(b.Lines) != 0 {
		t.Fatalf("zero quantity should remove the line, got %+v", b.Lines)
	}
	if _, err := s.Add("nope"); !errors.Is(err, ErrUnknownProduct) {
		t.Fatalf("unknown product: got %v", err)
	}
}

func TestBarcode(t *testing.T) {
	s := newTestService()
	b, err := s.AddByBarcode("2000000000060")
	if err != nil || b.Lines[0].Product.ID != "croissant" {
		t.Fatalf("barcode add: %+v, %v", b, err)
	}
	if _, err := s.AddByBarcode("0000"); !errors.Is(err, ErrUnknownBarcode) {
		t.Fatalf("unknown barcode: got %v", err)
	}
}

func TestPayResetsBasket(t *testing.T) {
	s := newTestService()
	if _, err := s.Pay(); !errors.Is(err, ErrEmptyBasket) {
		t.Fatalf("paying an empty basket: got %v", err)
	}
	s.Add("latte")
	r, err := s.Pay()
	if err != nil || r.Basket.TotalCents != 450 || r.Number != "0001" {
		t.Fatalf("receipt = %+v, %v", r, err)
	}
	if s.Basket().ItemCount != 0 {
		t.Fatal("basket should be empty after paying")
	}
}

func TestCatalogIsConsistent(t *testing.T) {
	s := newTestService()
	cats := map[string]bool{}
	for _, c := range s.Categories() {
		cats[c.ID] = true
	}
	barcodes := map[string]bool{}
	for _, p := range s.Products() {
		if !cats[p.CategoryID] {
			t.Errorf("%s has unknown category %q", p.ID, p.CategoryID)
		}
		if barcodes[p.Barcode] {
			t.Errorf("duplicate barcode %s", p.Barcode)
		}
		barcodes[p.Barcode] = true
		if p.PriceCents <= 0 {
			t.Errorf("%s has no price", p.ID)
		}
		if _, err := os.Stat(filepath.Join("..", "frontend", "public", p.Image)); err != nil {
			t.Errorf("%s has no photo: %v", p.ID, err)
		}
	}
}
