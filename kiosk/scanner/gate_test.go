package scanner

import (
	"slices"
	"testing"
	"time"
)

const code = "2000000000060"

var t0 = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

// feed sends the same reads every 100 ms from start and returns every scan.
func feed(g *Gate, start time.Time, frames [][]string) (scans []string, end time.Time) {
	now := start
	for _, f := range frames {
		scans = append(scans, g.Frame(f, now)...)
		now = now.Add(100 * time.Millisecond)
	}
	return scans, now
}

func repeat(codes []string, n int) [][]string {
	out := make([][]string, n)
	for i := range out {
		out[i] = codes
	}
	return out
}

func TestGateNeedsTwoReads(t *testing.T) {
	g := NewGate(time.Second)
	if got := g.Frame([]string{code}, t0); len(got) != 0 {
		t.Fatalf("first read scanned: %v", got)
	}
	if got := g.Frame([]string{code}, t0.Add(100*time.Millisecond)); !slices.Equal(got, []string{code}) {
		t.Fatalf("second read = %v, want %v", got, []string{code})
	}
}

func TestGateOncePerVisit(t *testing.T) {
	g := NewGate(time.Second)
	scans, _ := feed(g, t0, repeat([]string{code}, 30))
	if len(scans) != 1 {
		t.Fatalf("30 frames in view gave %d scans, want 1", len(scans))
	}
}

func TestGateRescanAfterGap(t *testing.T) {
	g := NewGate(time.Second)
	scans, end := feed(g, t0, repeat([]string{code}, 5))
	// Out of view for 0.5 s: still the same visit.
	more, end := feed(g, end.Add(400*time.Millisecond), repeat([]string{code}, 5))
	if len(scans)+len(more) != 1 {
		t.Fatalf("short gap gave %d scans, want 1", len(scans)+len(more))
	}
	// Out of view for 1.1 s: a new visit, scanned again.
	again, _ := feed(g, end.Add(1100*time.Millisecond), repeat([]string{code}, 3))
	if len(again) != 1 {
		t.Fatalf("after a 1.1 s gap got %d scans, want 1", len(again))
	}
}

func TestGateIgnoresSingleMisread(t *testing.T) {
	g := NewGate(time.Second)
	frames := [][]string{{code}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {"2000000000077"}}
	scans, _ := feed(g, t0, frames)
	if len(scans) != 0 {
		t.Fatalf("single reads scanned: %v", scans)
	}
}

// A bag in motion blurs: zbar misses reads for a second or more while the
// code never left view. That is still one item.
func TestVisitGapSurvivesBlurryStretch(t *testing.T) {
	g := NewGate(visitGap)
	var frames [][]string
	for range 4 {
		frames = append(frames, repeat([]string{code}, 3)...)
		frames = append(frames, repeat(nil, 15)...) // 1.5 s of missed reads
	}
	scans, _ := feed(g, t0, frames)
	if len(scans) != 1 {
		t.Fatalf("blurry stretch gave %d scans, want 1", len(scans))
	}
}
