//go:build linux && cgo

package scanner

import (
	"image"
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
