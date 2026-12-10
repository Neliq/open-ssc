//go:build linux && cgo

package scanner

/*
#cgo LDFLAGS: -lzbar
#include <stdlib.h>
#include <zbar.h>

static zbar_image_scanner_t *scanner_new(void) {
	zbar_image_scanner_t *s = zbar_image_scanner_create();
	// Only the product barcodes the catalog accepts (EAN-8 and EAN-13), and
	// QR codes, whose text is looked up like a barcode.
	zbar_image_scanner_set_config(s, ZBAR_NONE, ZBAR_CFG_ENABLE, 0);
	zbar_image_scanner_set_config(s, ZBAR_EAN13, ZBAR_CFG_ENABLE, 1);
	zbar_image_scanner_set_config(s, ZBAR_EAN8, ZBAR_CFG_ENABLE, 1);
	zbar_image_scanner_set_config(s, ZBAR_QRCODE, ZBAR_CFG_ENABLE, 1);
	return s;
}
*/
import "C"

import (
	"image"
	"strings"
)

// Decoder finds EAN-8 and EAN-13 barcodes and QR codes in grayscale frames. It is not
// safe for concurrent use.
type Decoder struct {
	s *C.zbar_image_scanner_t
}

// NewDecoder returns a decoder; Close frees it.
func NewDecoder() *Decoder {
	return &Decoder{s: C.scanner_new()}
}

// Close frees the decoder.
func (d *Decoder) Close() {
	if d.s != nil {
		C.zbar_image_scanner_destroy(d.s)
		d.s = nil
	}
}

// Decode returns the barcodes found in img, in the order zbar reports them.
func (d *Decoder) Decode(img *image.Gray) []string {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return nil
	}
	pix := img.Pix
	if img.Stride != w || b.Min != (image.Point{}) {
		pix = make([]byte, w*h)
		for y := 0; y < h; y++ {
			copy(pix[y*w:(y+1)*w], img.Pix[img.PixOffset(b.Min.X, b.Min.Y+y):])
		}
	}
	buf := C.CBytes(pix[:w*h])
	defer C.free(buf)

	zimg := C.zbar_image_create()
	defer C.zbar_image_destroy(zimg)
	C.zbar_image_set_format(zimg, C.ulong('Y'|'8'<<8|'0'<<16|'0'<<24))
	C.zbar_image_set_size(zimg, C.uint(w), C.uint(h))
	C.zbar_image_set_data(zimg, buf, C.ulong(w*h), nil)

	if C.zbar_scan_image(d.s, zimg) <= 0 {
		return nil
	}
	var codes []string
	for sym := C.zbar_image_first_symbol(zimg); sym != nil; sym = C.zbar_symbol_next(sym) {
		// A QR code's text may end in a newline; the catalog's barcodes don't.
		codes = append(codes, strings.TrimSpace(C.GoString(C.zbar_symbol_get_data(sym))))
	}
	return codes
}
