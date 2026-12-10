package checkout

import (
	"errors"
	"testing"

	"openssc/catalog"
	"openssc/kiosk/catalogsync"
)

func newTestService() *Service {
	s := NewService()
	s.emit = nil
	cat, _ := catalog.Seed()
	s.SetCatalog(cat)
	return s
}

// withPrice returns the seed catalog at version v with one product repriced
// (or removed, when cents is 0).
func withPrice(v int64, id string, cents int64) catalog.Catalog {
	cat, _ := catalog.Seed()
	cat.Version = v
	out := cat.Products[:0]
	for _, p := range cat.Products {
		if p.ID == id {
			if cents == 0 {
				continue
			}
			p.PriceCents = cents
		}
		out = append(out, p)
	}
	cat.Products = out
	return cat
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

func TestBasketKeepsPriceAfterCatalogChange(t *testing.T) {
	s := newTestService()
	s.Add("croissant") // 325
	s.SetCatalog(withPrice(2, "croissant", 400))
	b := s.Basket()
	if b.Lines[0].Product.PriceCents != 325 || b.TotalCents != 325 {
		t.Fatalf("line repriced: %+v total %d", b.Lines[0], b.TotalCents)
	}
	b, _ = s.Add("croissant")
	if b.Lines[0].Quantity != 2 || b.TotalCents != 650 {
		t.Fatalf("adding again should keep the line's price: %+v total %d", b.Lines[0], b.TotalCents)
	}
	b, _ = s.Add("baguette")
	if b.TotalCents != 650+280 {
		t.Fatalf("total %d", b.TotalCents)
	}
}

func TestRemovedProductStaysInBasket(t *testing.T) {
	s := newTestService()
	s.Add("donut")
	s.SetCatalog(withPrice(2, "donut", 0))
	if b := s.Basket(); len(b.Lines) != 1 || b.Lines[0].Product.ID != "donut" {
		t.Fatalf("donut left the basket: %+v", b.Lines)
	}
	if _, err := s.Add("donut"); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("Add removed product: got %v, want ErrNotAvailable", err)
	}
	b, err := s.SetQuantity("donut", 3)
	if err != nil || b.Lines[0].Quantity != 3 || b.TotalCents != 3*225 {
		t.Fatalf("SetQuantity on snapshot: %+v %v", b, err)
	}
	b, _ = s.Remove("donut")
	if len(b.Lines) != 0 {
		t.Fatal("remove failed")
	}
	if _, err := s.Add("donut"); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("Add after removal from basket: got %v, want ErrNotAvailable", err)
	}
}

func TestAddByBarcodeNotAvailable(t *testing.T) {
	s := newTestService()
	s.SetCatalog(withPrice(2, "croissant", 0))
	if _, err := s.AddByBarcode("2000000000060"); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("got %v, want ErrNotAvailable", err)
	}
}

func TestSyncStartsEmptyThenLoads(t *testing.T) {
	s := NewService()
	s.emit = nil
	if len(s.Products()) != 0 || s.Status().HasCatalog {
		t.Fatalf("fresh service: %d products, status %+v", len(s.Products()), s.Status())
	}
	if _, err := s.Add("croissant"); !errors.Is(err, ErrUnknownProduct) {
		t.Fatalf("got %v", err)
	}
	cat, _ := catalog.Seed()
	s.SetCatalog(cat)
	if len(s.Products()) != 19 || len(s.Categories()) != 4 || !s.Status().HasCatalog {
		t.Fatalf("after SetCatalog: %d products, status %+v", len(s.Products()), s.Status())
	}
}

func TestEmitsCatalogAndStatus(t *testing.T) {
	s := NewService()
	got := map[string]int{}
	s.emit = func(name string, _ any) { got[name]++ }
	cat, _ := catalog.Seed()
	s.SetCatalog(cat)
	s.SetStatus(catalogsync.Status{Connected: true})
	s.Add("croissant")
	if got[CatalogChanged] != 1 || got[SyncStatus] < 1 || got[BasketChanged] != 1 {
		t.Fatalf("events %v", got)
	}
}

// scanResults collects the scan results s announces.
func scanResults(s *Service) *[]ScanResult {
	var got []ScanResult
	s.emit = func(name string, data any) {
		if name == ScanResultEvent {
			got = append(got, data.(ScanResult))
		}
	}
	return &got
}

func TestScanAddsAndAnnounces(t *testing.T) {
	s := newTestService()
	got := scanResults(s)
	s.Scan("2000000000060")
	if b := s.Basket(); b.ItemCount != 1 || b.Lines[0].Product.ID != "croissant" {
		t.Fatalf("basket after scan: %+v", b)
	}
	want := ScanResult{Barcode: "2000000000060", ProductID: "croissant", ProductName: "Butter croissant"}
	if len(*got) != 1 || (*got)[0] != want {
		t.Fatalf("announced %+v, want [%+v]", *got, want)
	}
}

func TestScanUnknownAnnouncesError(t *testing.T) {
	s := newTestService()
	got := scanResults(s)
	s.Scan("4006381333931")
	if s.Basket().ItemCount != 0 {
		t.Fatal("unknown barcode changed the basket")
	}
	if len(*got) != 1 || (*got)[0].Error != ErrUnknownBarcode.Error() || (*got)[0].ProductID != "" {
		t.Fatalf("announced %+v", *got)
	}
}

func TestScanNotAvailable(t *testing.T) {
	s := newTestService()
	s.SetCatalog(withPrice(2, "croissant", 0))
	got := scanResults(s)
	s.Scan("2000000000060")
	if len(*got) != 1 || (*got)[0].Error != ErrNotAvailable.Error() {
		t.Fatalf("announced %+v, want %q", *got, ErrNotAvailable)
	}
}

func TestScanIgnoredWhilePaused(t *testing.T) {
	s := newTestService()
	got := scanResults(s)
	s.SetScanning(false)
	s.Scan("2000000000060")
	if s.Basket().ItemCount != 0 || len(*got) != 0 {
		t.Fatalf("paused scan changed basket %+v or announced %+v", s.Basket(), *got)
	}
	s.SetScanning(true)
	s.Scan("2000000000060")
	if s.Basket().ItemCount != 1 {
		t.Fatal("scan after resuming didn't add")
	}
}

// Before the first catalog the screen shows "getting ready"; a scan then must
// not leave an error waiting to appear once the catalog loads.
func TestScanIgnoredWithoutCatalog(t *testing.T) {
	s := NewService()
	got := scanResults(s)
	s.Scan("2000000000060")
	if len(*got) != 0 {
		t.Fatalf("scan before the catalog announced %+v", *got)
	}
}
