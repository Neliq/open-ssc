//go:build linux && cgo

package scanner

import (
	"image"
	"image/draw"
	"math/rand/v2"
	"testing"
)

// frame returns a w x h noisy frame with a barcode in the middle, like a
// webcam picture of a product.
func frame(w, h int) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	r := rand.New(rand.NewPCG(1, 2))
	for i := range img.Pix {
		img.Pix[i] = uint8(60 + r.IntN(60))
	}
	bc := eanImage("2000000000060", 2)
	at := image.Pt((w-bc.Bounds().Dx())/2, (h-bc.Bounds().Dy())/2)
	draw.Draw(img, bc.Bounds().Add(at), bc, image.Point{}, draw.Src)
	return img
}

func benchDecode(b *testing.B, w, h int) {
	d := NewDecoder()
	defer d.Close()
	img := frame(w, h)
	if got := d.Decode(img); len(got) != 1 {
		b.Fatalf("decoded %v", got)
	}
	for b.Loop() {
		d.Decode(img)
	}
}

func BenchmarkDecode640(b *testing.B)  { benchDecode(b, 640, 480) }
func BenchmarkDecode1280(b *testing.B) { benchDecode(b, 1280, 720) }
