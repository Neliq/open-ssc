package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestValidBarcode(t *testing.T) {
	for code, want := range map[string]bool{
		"2000000000015": true,  // EAN-13
		"96385074":      true,  // EAN-8
		"2000000000016": false, // wrong check digit
		"12ab":          false,
		"123":           false,
		"":              false,
	} {
		if got := ValidBarcode(code); got != want {
			t.Errorf("ValidBarcode(%q) = %v, want %v", code, got, want)
		}
	}
}

func TestValidateProduct(t *testing.T) {
	cats := []Category{{ID: "bread", Name: "Bread"}}
	ok := Product{Name: "Loaf", CategoryID: "bread", PriceCents: 500}
	if err := ValidateProduct(ok, cats); err != nil {
		t.Fatalf("valid product refused: %v", err)
	}
	cases := map[string]func(p *Product){
		"name":       func(p *Product) { p.Name = "  " },
		"priceCents": func(p *Product) { p.PriceCents = 0 },
		"categoryId": func(p *Product) { p.CategoryID = "cakes" },
		"barcode":    func(p *Product) { p.Barcode = "2000000000016" },
	}
	for field, mutate := range cases {
		p := ok
		mutate(&p)
		var ve *ValidationError
		if err := ValidateProduct(p, cats); !errors.As(err, &ve) || ve.Field != field {
			t.Errorf("%s: got %v, want a ValidationError on %q", field, err, field)
		}
	}
	tooDear := ok
	tooDear.PriceCents = MaxPriceCents + 1
	var ve *ValidationError
	if err := ValidateProduct(tooDear, cats); !errors.As(err, &ve) || ve.Field != "priceCents" {
		t.Errorf("price above max: got %v", err)
	}
}

func TestSeed(t *testing.T) {
	cat, photos := Seed()
	if len(cat.Categories) != 4 || len(cat.Products) != 19 {
		t.Fatalf("seed has %d categories, %d products", len(cat.Categories), len(cat.Products))
	}
	barcodes := map[string]bool{}
	for _, p := range cat.Products {
		if err := ValidateProduct(p, cat.Categories); err != nil {
			t.Errorf("%s: %v", p.ID, err)
		}
		if barcodes[p.Barcode] {
			t.Errorf("%s: duplicate barcode", p.ID)
		}
		barcodes[p.Barcode] = true
		if len(photos[p.Image]) == 0 {
			t.Errorf("%s: no seed photo %q", p.ID, p.Image)
		}
		if !p.OnSale {
			t.Errorf("%s: seed product not on sale", p.ID)
		}
	}
}

func TestClientFetch(t *testing.T) {
	want := Catalog{Version: 3, Categories: []Category{{ID: "bread", Name: "Bread"}}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != CatalogPath {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("If-None-Match") == `"3"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"3"`)
		json.NewEncoder(w).Encode(want)
	}))
	defer srv.Close()
	c := NewClient(srv.URL, srv.Client())

	got, etag, notModified, err := c.Fetch(context.Background(), "")
	if err != nil || notModified || got.Version != 3 || etag != `"3"` || len(got.Categories) != 1 {
		t.Fatalf("Fetch = %+v, %q, %v, %v", got, etag, notModified, err)
	}
	_, _, notModified, err = c.Fetch(context.Background(), etag)
	if err != nil || !notModified {
		t.Fatalf("conditional Fetch: notModified=%v err=%v", notModified, err)
	}
}

func TestClientWatch(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": keep-alive\n\nevent: version\ndata: 7\n\n")
		w.(http.Flusher).Flush()
		<-release
	}))
	defer srv.Close()
	c := NewClient(srv.URL, srv.Client())

	ch, err := c.Watch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	select {
	case v := <-ch:
		if v != 7 {
			t.Fatalf("got version %d, want 7", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no version event")
	}
	close(release) // server ends the stream
	select {
	case _, open := <-ch:
		if open {
			t.Fatal("expected channel to close when the stream ends")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("channel did not close")
	}
}
