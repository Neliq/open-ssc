//go:build linux && cgo

package scanner

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"slices"
	"testing"
)

func TestDecodeEAN13(t *testing.T) {
	d := NewDecoder()
	defer d.Close()
	if got := d.Decode(eanImage("2000000000060", 3)); !slices.Equal(got, []string{"2000000000060"}) {
		t.Fatalf("Decode = %v, want [2000000000060]", got)
	}
	if got := d.Decode(image.NewGray(image.Rect(0, 0, 320, 240))); len(got) != 0 {
		t.Fatalf("blank frame decoded %v", got)
	}
}

// A QR code carrying a product barcode scans like the barcode itself, so
// shelf labels and receipts can print either.
func TestDecodeQRCode(t *testing.T) {
	f, err := os.Open("testdata/qr-2000000000060.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	gray := image.NewGray(src.Bounds())
	draw.Draw(gray, gray.Bounds(), src, src.Bounds().Min, draw.Src)

	d := NewDecoder()
	defer d.Close()
	if got := d.Decode(gray); !slices.Equal(got, []string{"2000000000060"}) {
		t.Fatalf("Decode = %v, want [2000000000060]", got)
	}
}
