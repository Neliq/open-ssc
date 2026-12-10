// Package scanner reads product barcodes (EAN-8, EAN-13) and QR codes from a
// camera and reports each one once, without showing any video. On Linux it
// reads the camera through V4L2 and decodes with zbar; elsewhere Run only
// logs that scanning is unavailable.
package scanner

import "time"

// visitGap is how long a code must go unread to be scanned again. zbar can
// miss a code for over a second while a bag moves, so 1 s counted one item
// twice; 2 s still lets a customer scan a second croissant at a normal pace.
const visitGap = 2 * time.Second

// Gate turns the codes decoded from each frame into scans. A code must be
// read in two frames before it counts, so a single misread adds nothing. It
// counts once while it stays in view, and again only after it was out of
// view for longer than the gap, so a customer can scan a second croissant by
// taking the first away and holding up the next.
type Gate struct {
	gap   time.Duration
	codes map[string]*visit
}

type visit struct {
	last    time.Time
	reads   int
	scanned bool
}

// NewGate returns a gate that ends a visit after gap without a read.
func NewGate(gap time.Duration) *Gate {
	return &Gate{gap: gap, codes: map[string]*visit{}}
}

// Frame records the codes read in one frame at now and returns the ones that
// just became scans.
func (g *Gate) Frame(codes []string, now time.Time) []string {
	for c, v := range g.codes {
		if now.Sub(v.last) > g.gap {
			delete(g.codes, c)
		}
	}
	var scans []string
	for _, c := range codes {
		v, ok := g.codes[c]
		if !ok {
			v = &visit{}
			g.codes[c] = v
		} else if v.last.Equal(now) {
			continue // the same code twice in one frame is one read
		}
		v.last = now
		v.reads++
		if v.reads >= 2 && !v.scanned {
			v.scanned = true
			scans = append(scans, c)
		}
	}
	return scans
}
