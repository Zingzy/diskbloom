package treemap

import (
	"math"
	"testing"
)

const eps = 1e-6

func TestSquarifyPreservesOrderAndCount(t *testing.T) {
	weights := []float64{6, 6, 4, 3, 2, 2, 1}
	rects := Squarify(weights, Rect{W: 600, H: 400}, 1.0)
	if len(rects) != len(weights) {
		t.Fatalf("got %d rects, want %d", len(rects), len(weights))
	}
}

func TestSquarifyAreaProportional(t *testing.T) {
	weights := []float64{6, 6, 4, 3, 2, 2, 1}
	area := Rect{W: 600, H: 400}
	rects := Squarify(weights, area, 1.0)

	var total float64
	for _, w := range weights {
		total += w
	}
	scale := area.Area() / total
	for i, r := range rects {
		want := weights[i] * scale
		if math.Abs(r.Area()-want) > 1e-3 {
			t.Errorf("rect %d area = %.4f, want %.4f", i, r.Area(), want)
		}
	}
}

func TestSquarifyCoversAreaWithoutOverlap(t *testing.T) {
	weights := []float64{10, 7, 5, 5, 3, 2, 2, 1, 1}
	area := Rect{X: 0, Y: 0, W: 100, H: 60}
	rects := Squarify(weights, area, 1.0)

	// Total covered area must equal the parent area.
	var covered float64
	for _, r := range rects {
		covered += r.Area()
		if r.X < -eps || r.Y < -eps || r.X+r.W > area.W+eps || r.Y+r.H > area.H+eps {
			t.Errorf("rect %+v escapes area %+v", r, area)
		}
	}
	if math.Abs(covered-area.Area()) > 1e-3 {
		t.Errorf("covered area = %.4f, want %.4f", covered, area.Area())
	}

	// No two rectangles may overlap.
	for i := 0; i < len(rects); i++ {
		for j := i + 1; j < len(rects); j++ {
			if overlap(rects[i], rects[j]) {
				t.Errorf("rects %d %+v and %d %+v overlap", i, rects[i], j, rects[j])
			}
		}
	}
}

func TestAspectIsVisual(t *testing.T) {
	e := engine{cellAspect: 2.0}
	// A rectangle twice as wide as tall is visually square when cells are
	// 2x taller than wide, so its corrected aspect should be ~1.0.
	if got := e.aspect(Rect{W: 2, H: 1}); math.Abs(got-1.0) > eps {
		t.Errorf("aspect(2x1, cellAspect=2) = %.4f, want ~1.0", got)
	}
	// A geometrically square rectangle looks tall, so aspect should be ~2.0.
	if got := e.aspect(Rect{W: 1, H: 1}); math.Abs(got-2.0) > eps {
		t.Errorf("aspect(1x1, cellAspect=2) = %.4f, want ~2.0", got)
	}
}

func TestSquarifyAspectCorrectionImprovesVisualSquareness(t *testing.T) {
	// Averaged over tiles, aspect correction should yield rectangles closer to
	// visually square than running with no correction.
	weights := []float64{8, 5, 4, 3, 3, 2, 2, 1, 1, 1}
	area := Rect{W: 120, H: 40}

	corrected := Squarify(weights, area, 2.1)
	naive := Squarify(weights, area, 1.0)

	measure := engine{cellAspect: 2.1}
	avg := func(rs []Rect) float64 {
		var s float64
		for _, r := range rs {
			s += measure.aspect(r)
		}
		return s / float64(len(rs))
	}
	if avg(corrected) >= avg(naive) {
		t.Errorf("corrected avg visual aspect %.3f not better than naive %.3f",
			avg(corrected), avg(naive))
	}
}

func TestSquarifyEmptyAndZero(t *testing.T) {
	if got := Squarify(nil, Rect{W: 10, H: 10}, 1); len(got) != 0 {
		t.Errorf("nil weights: got %d rects, want 0", len(got))
	}
	got := Squarify([]float64{0, 0}, Rect{W: 10, H: 10}, 1)
	if len(got) != 2 {
		t.Errorf("zero weights: got %d rects, want 2", len(got))
	}
}

func overlap(a, b Rect) bool {
	return a.X+a.W > b.X+eps && b.X+b.W > a.X+eps &&
		a.Y+a.H > b.Y+eps && b.Y+b.H > a.Y+eps
}
