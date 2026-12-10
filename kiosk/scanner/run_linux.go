//go:build linux && cgo

package scanner

import (
	"context"
	"errors"
	"log"
	"time"
)

const (
	retryEvery = 5 * time.Second
)

// Run scans with the camera at device until ctx ends, calling onScan once
// per barcode held up to it. Without a camera, or when it goes away, it logs
// and keeps retrying, so the kiosk works with taps alone meanwhile.
func Run(ctx context.Context, device string, onScan func(code string)) {
	dec := NewDecoder()
	defer dec.Close()
	gate := NewGate(visitGap)
	var lastErr string
	for ctx.Err() == nil {
		cam, err := OpenCamera(device, 640, 480)
		if err == nil {
			b := cam.img.Bounds()
			log.Printf("scanner: scanning with %s at %dx%d", device, b.Dx(), b.Dy())
			lastErr = ""
			err = scan(ctx, cam, dec, gate, onScan)
			cam.Close()
		}
		if ctx.Err() != nil {
			return
		}
		if msg := err.Error(); msg != lastErr {
			log.Printf("scanner: %s; retrying every %s", msg, retryEvery)
			lastErr = msg
		}
		select {
		case <-ctx.Done():
		case <-time.After(retryEvery):
		}
	}
}

func scan(ctx context.Context, cam *Camera, dec *Decoder, gate *Gate, onScan func(string)) error {
	// Every frame is decoded (about 11 ms each at 640x480): the more frames
	// zbar sees, the more chances it has to catch a moving barcode sharp.
	for ctx.Err() == nil {
		img, err := cam.Next()
		if errors.Is(err, errNoFrame) {
			continue
		}
		if err != nil {
			return err
		}
		for _, code := range gate.Frame(dec.Decode(img), time.Now()) {
			onScan(code)
		}
	}
	return ctx.Err()
}
