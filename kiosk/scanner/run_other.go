//go:build !linux || !cgo

package scanner

import (
	"context"
	"log"
)

// Run reports that camera scanning is only built for Linux (with cgo).
func Run(ctx context.Context, device string, onScan func(code string)) {
	log.Printf("scanner: camera scanning needs Linux with cgo; using taps only")
}
