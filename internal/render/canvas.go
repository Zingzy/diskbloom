package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
)

// cell is one terminal character with its styling.
type cell struct {
	ch   rune
	fg   string
	bg   string
	bold bool
}

// Canvas is a fixed-size grid of styled cells. Drawing primitives write into
// it; Render flattens it to an ANSI string for Bubble Tea's View.
type Canvas struct {
	w, h  int
	cells []cell
}

// NewCanvas returns a blank canvas filled with spaces.
func NewCanvas(w, h int) *Canvas {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	cells := make([]cell, w*h)
	for i := range cells {
		cells[i].ch = ' '
	}
	return &Canvas{w: w, h: h, cells: cells}
}

func (c *Canvas) in(x, y int) bool { return x >= 0 && y >= 0 && x < c.w && y < c.h }
func (c *Canvas) idx(x, y int) int { return y*c.w + x }

// FillGlyph fills a rectangle with a single glyph in the given foreground,
// leaving the background transparent. Used for soft shade washes (░▒▓).
func (c *Canvas) FillGlyph(x, y, w, h int, ch rune, fg string) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if c.in(i, j) {
				c.cells[c.idx(i, j)] = cell{ch: ch, fg: fg}
			}
		}
	}
}

// SetText writes s starting at (x,y), preserving each cell's width. It does not
// wrap; characters past the canvas edge are dropped.
func (c *Canvas) SetText(x, y int, s, fg, bg string, bold bool) {
	for _, r := range s {
		if !c.in(x, y) {
			x += runewidth.RuneWidth(r)
			continue
		}
		c.cells[c.idx(x, y)] = cell{ch: r, fg: fg, bg: bg, bold: bold}
		x += runewidth.RuneWidth(r)
	}
}

// addBox merges a box-drawing contribution at (x,y) with the line cell already
// there, keeping the existing background. Weights interact deliberately: a heavy
// box drawn over a light line replaces it, but a light box drawn over a heavy
// line defers — it merges into the heavy char and keeps the heavy color. That
// lets the thin nested mosaic fill a region right up to its heavy frame (and
// connect to it with heavy tees) without ever overwriting the frame.
func (c *Canvas) addBox(x, y, mask int, fg string, heavy bool) {
	if !c.in(x, y) {
		return
	}
	cur := c.cells[c.idx(x, y)]

	if !heavy {
		if hm, ok := heavyRuneToMask[cur.ch]; ok {
			merged := mask | hm
			r, ok := heavyMaskToRune[merged]
			if !ok {
				r = cur.ch
			}
			c.cells[c.idx(x, y)] = cell{ch: r, fg: cur.fg, bg: cur.bg, bold: cur.bold}
			return
		}
	}

	m2r, r2m := maskToRune, runeToMask
	if heavy {
		m2r, r2m = heavyMaskToRune, heavyRuneToMask
	}
	merged := mask | r2m[cur.ch] // merge only with a same-weight line char
	r, ok := m2r[merged]
	if !ok {
		r = m2r[mask]
	}
	c.cells[c.idx(x, y)] = cell{ch: r, fg: fg, bg: cur.bg, bold: cur.bold}
}

// DrawRoundedBox outlines a rectangle with thin rounded corners.
func (c *Canvas) DrawRoundedBox(x, y, w, h int, fg string) { c.drawBox(x, y, w, h, fg, false) }

// DrawHeavyBox outlines a rectangle with thick (heavy) lines, for top-level
// regions and pane frames.
func (c *Canvas) DrawHeavyBox(x, y, w, h int, fg string) { c.drawBox(x, y, w, h, fg, true) }

func (c *Canvas) drawBox(x, y, w, h int, fg string, heavy bool) {
	if w < 2 || h < 2 {
		return
	}
	left, right := x, x+w-1
	top, bottom := y, y+h-1

	for i := left + 1; i < right; i++ {
		c.addBox(i, top, dirLeft|dirRight, fg, heavy)
		c.addBox(i, bottom, dirLeft|dirRight, fg, heavy)
	}
	for j := top + 1; j < bottom; j++ {
		c.addBox(left, j, dirUp|dirDown, fg, heavy)
		c.addBox(right, j, dirUp|dirDown, fg, heavy)
	}
	c.addBox(left, top, dirDown|dirRight, fg, heavy)
	c.addBox(right, top, dirDown|dirLeft, fg, heavy)
	c.addBox(left, bottom, dirUp|dirRight, fg, heavy)
	c.addBox(right, bottom, dirUp|dirLeft, fg, heavy)
}

// Render flattens the canvas to a string, coalescing runs of identically-styled
// cells so we build one Lipgloss style per run rather than per cell.
func (c *Canvas) Render() string {
	var b strings.Builder
	for y := 0; y < c.h; y++ {
		x := 0
		for x < c.w {
			start := x
			cur := c.cells[c.idx(x, y)]
			var run strings.Builder
			for x < c.w {
				nc := c.cells[c.idx(x, y)]
				if nc.fg != cur.fg || nc.bg != cur.bg || nc.bold != cur.bold {
					break
				}
				run.WriteRune(nc.ch)
				x++
			}
			b.WriteString(styleRun(cur, run.String()))
			_ = start
		}
		if y < c.h-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func styleRun(c cell, s string) string {
	st := lipgloss.NewStyle()
	if c.fg != "" {
		st = st.Foreground(lipgloss.Color(c.fg))
	}
	if c.bg != "" {
		st = st.Background(lipgloss.Color(c.bg))
	}
	if c.bold {
		st = st.Bold(true)
	}
	return st.Render(s)
}
