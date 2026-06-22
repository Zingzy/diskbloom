// Package treemap implements the squarified treemap layout algorithm
// (Bruls, Huizing & van Wijk, "Squarified Treemaps", 2000).
//
// It is pure geometry: given a list of non-negative weights and a target
// rectangle, it produces one sub-rectangle per weight whose area is
// proportional to that weight, while keeping rectangles as close to square as
// possible. Rendering, rounding to terminal cells, and color are the caller's
// concern.
//
// Terminal cells are taller than they are wide, so a geometrically square
// rectangle looks like a tall sliver on screen. The layout corrects for this
// by judging "squareness" in visual space (width vs height * cellAspect) while
// keeping all coordinates in real cell space, so the rectangles still tile the
// area exactly.
package treemap

import (
	"math"
	"sort"
)

// Rect is an axis-aligned rectangle in continuous cell coordinates with the
// origin at the top-left. Width and height are always non-negative.
type Rect struct {
	X, Y, W, H float64
}

// Area returns the rectangle's area.
func (r Rect) Area() float64 { return r.W * r.H }

// Squarify lays out weights within area and returns one Rect per input weight,
// in the SAME order as the input (not sorted).
//
// cellAspect is the height-to-width ratio of a terminal cell (~2.0–2.5). Pass
// 1.0 to treat cells as square.
func Squarify(weights []float64, area Rect, cellAspect float64) []Rect {
	n := len(weights)
	out := make([]Rect, n)
	if n == 0 || area.W <= 0 || area.H <= 0 {
		return out
	}
	if cellAspect <= 0 {
		cellAspect = 1
	}

	// Sort indices by weight descending; squarified treemaps require the
	// largest items first. We keep the mapping so results return in input order.
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return weights[idx[a]] > weights[idx[b]] })

	var total float64
	for _, w := range weights {
		if w > 0 {
			total += w
		}
	}
	if total <= 0 {
		return out
	}

	// Convert weights to areas that exactly fill the target rectangle.
	norm := area.Area() / total
	areas := make([]float64, n)
	for i, j := range idx {
		if w := weights[j]; w > 0 {
			areas[i] = w * norm
		}
	}

	eng := engine{cellAspect: cellAspect}
	placed := make([]Rect, 0, n)
	eng.squarify(areas, &placed, area)

	for i, r := range placed {
		out[idx[i]] = r
	}
	return out
}

// engine carries the cell-aspect correction through the recursion.
type engine struct{ cellAspect float64 }

// squarify recursively places `areas` (already proportional to the free space)
// into r, appending one Rect per area to *placed in the same order.
func (e engine) squarify(areas []float64, placed *[]Rect, r Rect) {
	switch len(areas) {
	case 0:
		return
	case 1:
		*placed = append(*placed, r)
		return
	}

	// Grow the current row while adding the next item does not worsen the
	// worst (largest) aspect ratio in the row.
	i := 1
	for i < len(areas) && e.worst(areas[:i], r) >= e.worst(areas[:i+1], r) {
		i++
	}

	row, rest := areas[:i], areas[i:]
	*placed = append(*placed, e.layout(row, r)...)
	e.squarify(rest, placed, e.leftover(row, r))
}

// isWide reports whether r is visually wider than it is tall, accounting for
// the cell aspect ratio. Rows are laid along the shorter visual side.
func (e engine) isWide(r Rect) bool { return r.W >= r.H*e.cellAspect }

// layout places a frozen row along the shorter visual side of r.
func (e engine) layout(row []float64, r Rect) []Rect {
	if e.isWide(r) {
		return layoutVertical(row, r) // strip down the left edge
	}
	return layoutHorizontal(row, r) // strip across the top edge
}

// leftover returns the free rectangle remaining after placing row in r.
func (e engine) leftover(row []float64, r Rect) Rect {
	s := sum(row)
	if e.isWide(r) {
		w := s / r.H
		return Rect{X: r.X + w, Y: r.Y, W: r.W - w, H: r.H}
	}
	h := s / r.W
	return Rect{X: r.X, Y: r.Y + h, W: r.W, H: r.H - h}
}

// worst returns the largest visual aspect ratio (>= 1) among the rectangles
// produced by laying out row in r. Lower is better (closer to square).
func (e engine) worst(row []float64, r Rect) float64 {
	w := 1.0
	for _, rc := range e.layout(row, r) {
		if a := e.aspect(rc); a > w {
			w = a
		}
	}
	return w
}

// aspect returns the on-screen aspect ratio (>= 1) of a rectangle, correcting
// for the cell height-to-width ratio. A rectangle that looks square on screen
// returns ~1.0.
func (e engine) aspect(r Rect) float64 {
	if r.W <= 0 || r.H <= 0 {
		return math.Inf(1)
	}
	vw, vh := r.W, r.H*e.cellAspect
	if vw > vh {
		return vw / vh
	}
	return vh / vw
}

// layoutVertical stacks items top-to-bottom in a fixed-width strip on the left.
func layoutVertical(row []float64, r Rect) []Rect {
	w := sum(row) / r.H
	rects := make([]Rect, 0, len(row))
	y := r.Y
	for _, a := range row {
		h := a / w
		rects = append(rects, Rect{X: r.X, Y: y, W: w, H: h})
		y += h
	}
	return rects
}

// layoutHorizontal places items left-to-right in a fixed-height strip on top.
func layoutHorizontal(row []float64, r Rect) []Rect {
	h := sum(row) / r.W
	rects := make([]Rect, 0, len(row))
	x := r.X
	for _, a := range row {
		w := a / h
		rects = append(rects, Rect{X: x, Y: r.Y, W: w, H: h})
		x += w
	}
	return rects
}

func sum(xs []float64) float64 {
	var s float64
	for _, x := range xs {
		s += x
	}
	return s
}
