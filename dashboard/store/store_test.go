package store

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openssc/catalog"
)

func openTest(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir
}

func pngBytes(t *testing.T, alpha uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for x := range 4 {
		for y := range 4 {
			img.Set(x, y, color.NRGBA{200, 120, 40, 255})
		}
	}
	img.Set(0, 0, color.NRGBA{0, 0, 0, alpha})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestOpenSeedsOnce(t *testing.T) {
	s, dir := openTest(t)
	cat, err := s.Catalog(false)
	if err != nil || len(cat.Products) != 19 || len(cat.Categories) != 4 {
		t.Fatalf("seeded catalog: %d products, %d categories, %v", len(cat.Products), len(cat.Categories), err)
	}
	for _, p := range cat.Products {
		if !strings.HasPrefix(p.Image, catalog.MediaPrefix) {
			t.Fatalf("%s image %q not under %s", p.ID, p.Image, catalog.MediaPrefix)
		}
		if _, err := os.Stat(filepath.Join(s.PhotoDir(), strings.TrimPrefix(p.Image, catalog.MediaPrefix))); err != nil {
			t.Fatalf("%s photo missing: %v", p.ID, err)
		}
	}
	s.Close()
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	cat2, _ := s2.Catalog(false)
	if len(cat2.Products) != 19 {
		t.Fatalf("reopen has %d products, want 19", len(cat2.Products))
	}
}

func TestSaveProductBumpsVersionAndNotifies(t *testing.T) {
	s, _ := openTest(t)
	var notified int64
	s.OnChange(func(v int64) { notified = v })
	before := s.Version()

	cat, _ := s.Catalog(false)
	p := cat.Products[0]
	p.PriceCents = 999
	saved, err := s.SaveProduct(p)
	if err != nil {
		t.Fatal(err)
	}
	if saved.PriceCents != 999 || s.Version() != before+1 || notified != before+1 {
		t.Fatalf("price %d, version %d (was %d), notified %d", saved.PriceCents, s.Version(), before, notified)
	}
	cat, _ = s.Catalog(false)
	if cat.Version != s.Version() || cat.Products[0].PriceCents != 999 {
		t.Fatalf("catalog not updated: %+v", cat.Products[0])
	}
}

func TestSaveProductRejectsDuplicateBarcode(t *testing.T) {
	s, _ := openTest(t)
	cat, _ := s.Catalog(false)
	p := cat.Products[1]
	p.Barcode = cat.Products[0].Barcode
	if _, err := s.SaveProduct(p); !errors.Is(err, ErrDuplicateBarcode) {
		t.Fatalf("got %v, want ErrDuplicateBarcode", err)
	}
	var ve *catalog.ValidationError
	if _, err := s.SaveProduct(p); !errors.As(err, &ve) || ve.Field != "barcode" {
		t.Fatalf("duplicate barcode should be a field error on barcode, got %v", err)
	}
}

func TestSaveProductValidates(t *testing.T) {
	s, _ := openTest(t)
	var ve *catalog.ValidationError
	if _, err := s.SaveProduct(catalog.Product{Name: "x", CategoryID: "bread"}); !errors.As(err, &ve) || ve.Field != "priceCents" {
		t.Fatalf("got %v", err)
	}
	if _, err := s.SaveProduct(catalog.Product{ID: "nope", Name: "x", CategoryID: "bread", PriceCents: 100}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown ID: got %v, want ErrNotFound", err)
	}
}

func TestNewProductGetsUniqueID(t *testing.T) {
	s, _ := openTest(t)
	a, err := s.SaveProduct(catalog.Product{Name: "Seeded Rolls!", CategoryID: "bread", PriceCents: 100, OnSale: true})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SaveProduct(catalog.Product{Name: "Seeded rolls", CategoryID: "bread", PriceCents: 100})
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "seeded-rolls" || b.ID != "seeded-rolls-2" {
		t.Fatalf("ids %q, %q", a.ID, b.ID)
	}
	c, _ := s.SaveProduct(catalog.Product{Name: "Baguette", CategoryID: "bread", PriceCents: 100})
	if c.ID != "baguette-2" {
		t.Fatalf("collision with seed id: %q", c.ID)
	}
}

func TestCatalogOnlyOnSale(t *testing.T) {
	s, _ := openTest(t)
	if err := s.SetOnSale("donut", false); err != nil {
		t.Fatal(err)
	}
	has := func(c catalog.Catalog) bool {
		for _, p := range c.Products {
			if p.ID == "donut" {
				return true
			}
		}
		return false
	}
	onSale, _ := s.Catalog(true)
	all, _ := s.Catalog(false)
	if has(onSale) || !has(all) {
		t.Fatalf("off-sale donut: in kiosk catalog=%v, in full catalog=%v", has(onSale), has(all))
	}
	if err := s.SetOnSale("missing", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestDeleteProduct(t *testing.T) {
	s, _ := openTest(t)
	if err := s.DeleteProduct("donut"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteProduct("donut"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}

func TestCategories(t *testing.T) {
	s, _ := openTest(t)
	if err := s.DeleteCategory("bread"); !errors.Is(err, ErrCategoryInUse) {
		t.Fatalf("got %v, want ErrCategoryInUse", err)
	}
	c, err := s.SaveCategory(catalog.Category{Name: "Seasonal", Position: 4})
	if err != nil || c.ID != "seasonal" {
		t.Fatalf("new category %+v, %v", c, err)
	}
	c.Name = "Holiday specials"
	if _, err := s.SaveCategory(c); err != nil {
		t.Fatal(err)
	}
	var ve *catalog.ValidationError
	if _, err := s.SaveCategory(catalog.Category{Name: " "}); !errors.As(err, &ve) {
		t.Fatalf("blank name: %v", err)
	}
	if err := s.DeleteCategory("seasonal"); err != nil {
		t.Fatal(err)
	}
}

func TestPutPhotoRejectsOpaque(t *testing.T) {
	s, _ := openTest(t)
	var ve *catalog.ValidationError

	var jb bytes.Buffer
	jpeg.Encode(&jb, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil)
	big := append(pngBytes(t, 0), make([]byte, catalog.MaxPhotoBytes)...)
	for name, data := range map[string][]byte{
		"jpeg":   jb.Bytes(),
		"opaque": pngBytes(t, 255),
		"large":  big,
		"junk":   []byte("hello"),
	} {
		if _, err := s.PutPhoto(data); !errors.As(err, &ve) || ve.Field != "image" {
			t.Errorf("%s: got %v, want field error on image", name, err)
		}
	}

	good := pngBytes(t, 0)
	img1, err := s.PutPhoto(good)
	if err != nil {
		t.Fatal(err)
	}
	img2, _ := s.PutPhoto(good)
	if img1 != img2 || !strings.HasPrefix(img1, catalog.MediaPrefix) || !strings.HasSuffix(img1, ".png") {
		t.Fatalf("image paths %q, %q", img1, img2)
	}
	if _, err := os.Stat(filepath.Join(s.PhotoDir(), strings.TrimPrefix(img1, catalog.MediaPrefix))); err != nil {
		t.Fatal(err)
	}
}

// A rename carrying a stale position must not undo a reorder.
func TestRenameKeepsPosition(t *testing.T) {
	s, _ := openTest(t)
	stale, _ := s.categories()
	if err := s.ReorderCategories([]string{"drinks", "bread", "pastries", "sweets"}); err != nil {
		t.Fatal(err)
	}
	bread := stale[0] // still says position 0
	bread.Name = "Loaves"
	if _, err := s.SaveCategory(bread); err != nil {
		t.Fatal(err)
	}
	cats, _ := s.categories()
	got := []string{}
	for _, c := range cats {
		got = append(got, c.Name)
	}
	if strings.Join(got, ",") != "Drinks,Loaves,Pastries,Cakes & cookies" {
		t.Fatalf("order after rename = %v", got)
	}
}

func TestReorderCategoriesIsOneChange(t *testing.T) {
	s, _ := openTest(t)
	before := s.Version()
	if err := s.ReorderCategories([]string{"sweets", "drinks", "bread", "pastries"}); err != nil {
		t.Fatal(err)
	}
	if s.Version() != before+1 {
		t.Fatalf("version %d → %d, want one bump", before, s.Version())
	}
	cats, _ := s.categories()
	for i, want := range []string{"sweets", "drinks", "bread", "pastries"} {
		if cats[i].ID != want || cats[i].Position != i {
			t.Fatalf("cats[%d] = %+v, want %s at %d", i, cats[i], want, i)
		}
	}
	for _, bad := range [][]string{{"sweets", "drinks", "bread"}, {"sweets", "drinks", "bread", "nope"}, {"sweets", "sweets", "bread", "pastries"}} {
		if err := s.ReorderCategories(bad); err == nil {
			t.Errorf("ReorderCategories(%v) = nil, want error", bad)
		}
	}
}

// Two stores on one database (a second dashboard window) must never hand out
// the same version twice.
func TestVersionComesFromDatabase(t *testing.T) {
	a, dir := openTest(t)
	b, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := a.SetOnSale("croissant", false); err != nil {
		t.Fatal(err)
	}
	if err := b.SetOnSale("croissant", true); err != nil {
		t.Fatal(err)
	}
	if b.Version() <= a.Version() {
		t.Fatalf("b version %d not after a's %d", b.Version(), a.Version())
	}
}
