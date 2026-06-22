package render

import (
	"fmt"
	"math"

	"diskbloom/internal/scan"
	"diskbloom/internal/theme"
	"diskbloom/internal/treemap"

	"github.com/mattn/go-runewidth"
)

// Tuning constants for the terminal treemap.
const (
	// CellAspect is how many times taller a terminal cell is than it is wide.
	// Used to keep tiles looking square rather than as vertical slivers.
	CellAspect = 2.1

	minTileW = 6 // tiles narrower than this are not worth drawing
	minTileH = 2
)

// Tile binds a scanned node to its integer position in the treemap.
type Tile struct {
	Node    *scan.Node
	Index   int // index into the source children slice
	X, Y    int
	W, H    int
}

// Layout squarifies children into integer tiles filling a w×h area. Tiles too
// small to render are omitted; their count is returned so the caller can show a
// "+N more" hint instead of silently hiding them.
func Layout(children []*scan.Node, w, h int) (tiles []Tile, hidden int) {
	if w <= 0 || h <= 0 || len(children) == 0 {
		return nil, len(children)
	}
	weights := make([]float64, len(children))
	for i, c := range children {
		weights[i] = float64(c.Disk)
		if weights[i] <= 0 {
			weights[i] = 1 // give empty items a sliver so ordering is stable
		}
	}
	rects := treemap.Squarify(weights, treemap.Rect{W: float64(w), H: float64(h)}, CellAspect)
	for i, r := range rects {
		t := snap(r, w, h)
		t.Node = children[i]
		t.Index = i
		if t.W < minTileW || t.H < minTileH {
			hidden++
			continue
		}
		tiles = append(tiles, t)
	}
	return tiles, hidden
}

// snap rounds a float rect to integer cells using inclusive bounds, so that
// neighboring tiles share a boundary column/row (their borders fuse into one
// line) rather than drawing two adjacent lines. The far edges are clamped to
// the canvas so the outermost tiles form the frame.
func snap(r treemap.Rect, w, h int) Tile {
	left := int(math.Round(r.X))
	top := int(math.Round(r.Y))
	right := min(int(math.Round(r.X+r.W)), w-1)
	bottom := min(int(math.Round(r.Y+r.H)), h-1)
	return Tile{X: left, Y: top, W: right - left + 1, H: bottom - top + 1}
}

// FillMode controls whether leaf cells are filled or left as outlines.
type FillMode int

const (
	FillOutline FillMode = iota // transparent outlines only
	FillSolid                   // a faint ░ wash inside leaf cells
)

// Next toggles the fill mode.
func (f FillMode) Next() FillMode { return (f + 1) % 2 }

// Label names the mode for the status bar.
func (f FillMode) Label() string {
	if f == FillSolid {
		return "solid"
	}
	return "outline"
}

// Limits for the nested (recursive) treemap.
const (
	maxNestDepth = 3  // levels below the top-level tiles to subdivide
	nestChildCap = 64 // most children squarified per node (the largest ones)
	minSubW      = 8  // a region must be this big to subdivide further
	minSubH      = 4
)

// DrawTreemap renders the treemap. Each top-level tile (a child of the current
// folder) is recursively subdivided to show its contents — so a folder that
// dominates a level reads as a mosaic of its files rather than one empty block,
// the way WizTree does it. Selection outlines and labels are drawn on top of the
// top-level regions; the tree pane carries the names for the detail inside.
func DrawTreemap(c *Canvas, tiles []Tile, selected int, th theme.Theme, originX int, mode FillMode, colorOf func(*scan.Node) string, selColor string) {
	// Heavy region frames first, so they fuse cleanly with each other and with
	// the (also heavy) tree-pane frame before any thin lines are drawn.
	for _, t := range tiles {
		if t.Index != selected {
			c.DrawHeavyBox(t.X+originX, t.Y, t.W, t.H, dimColor(colorOf(t.Node), shareOfParent(t.Node), th))
		}
	}
	// Nested contents fill the whole region (no padding); the thin lines defer to
	// the heavy frame where they meet it, so the mosaic sticks right to the edge.
	for _, t := range tiles {
		if len(t.Node.Children) > 0 {
			drawTreemapNode(c, t.Node, t.X+originX, t.Y, t.W, t.H, 1, mode, th, colorOf)
		} else if mode == FillSolid && t.W >= 3 && t.H >= 3 {
			col := dimColor(colorOf(t.Node), shareOfParent(t.Node), th)
			c.FillGlyph(t.X+originX+1, t.Y+1, t.W-2, t.H-2, '░', blend(th.MutedHex, col, 0.5))
		}
	}
	// Selected frame on top, in the selection color (white when the treemap is
	// focused, a dim accent when focus is on the tree pane).
	if st, ok := selectedTile(tiles, selected); ok {
		c.DrawHeavyBox(st.X+originX, st.Y, st.W, st.H, selColor)
	}
	for _, t := range tiles {
		drawTileLabel(c, t, t.Index == selected, th, originX, colorOf, selColor)
	}
}

// drawTreemapNode recursively subdivides node into the rectangle [x,y,w,h],
// outlining each child. Folders big enough recurse (and get a faint frame);
// everything else is drawn as a leaf cell, optionally filled.
func drawTreemapNode(c *Canvas, node *scan.Node, x, y, w, h, depth int, mode FillMode, th theme.Theme, colorOf func(*scan.Node) string) {
	if w < 2 || h < 2 || len(node.Children) == 0 {
		return
	}
	children := node.Children
	if len(children) > nestChildCap {
		children = children[:nestChildCap] // children are sorted largest-first
	}
	weights := make([]float64, len(children))
	for i, ch := range children {
		if weights[i] = float64(ch.Disk); weights[i] <= 0 {
			weights[i] = 1
		}
	}
	rects := treemap.Squarify(weights, treemap.Rect{X: float64(x), Y: float64(y), W: float64(w), H: float64(h)}, CellAspect)
	maxX, maxY := x+w-1, y+h-1
	for i, r := range rects {
		ch := children[i]
		sx, sy, sw, sh := snapAbs(r, maxX, maxY)
		if sw < 2 || sh < 2 {
			continue
		}
		if ch.IsDir && len(ch.Children) > 0 && depth < maxNestDepth && sw >= minSubW && sh >= minSubH {
			drawTreemapNode(c, ch, sx, sy, sw, sh, depth+1, mode, th, colorOf)
			c.DrawRoundedBox(sx, sy, sw, sh, dimColor(theme.FolderNeutral, shareOfParent(ch), th))
			continue
		}
		col := dimColor(colorOf(ch), shareOfParent(ch), th)
		if mode == FillSolid && sw >= 3 && sh >= 3 {
			c.FillGlyph(sx+1, sy+1, sw-2, sh-2, '░', blend(th.MutedHex, col, 0.5))
		}
		c.DrawRoundedBox(sx, sy, sw, sh, col)
	}
}

// snapAbs rounds a float rect to inclusive integer cell bounds, clamped to the
// parent's far edges so children share boundary lines (fused borders).
func snapAbs(r treemap.Rect, maxX, maxY int) (x, y, w, h int) {
	left := int(math.Round(r.X))
	top := int(math.Round(r.Y))
	right := min(int(math.Round(r.X+r.W)), maxX)
	bottom := min(int(math.Round(r.Y+r.H)), maxY)
	return left, top, right - left + 1, bottom - top + 1
}

// DrawMessage outlines a region and centers a single line of text in it, used
// for empty/too-small states in the treemap pane.
func DrawMessage(c *Canvas, x0, width, height int, text, borderHex, fgHex string) {
	c.DrawHeavyBox(x0, 0, width, height, borderHex)
	tx := x0 + 1 + centerPad(runewidth.StringWidth(text), width-2)
	c.SetText(tx, height/2, text, fgHex, "", false)
}

// dimColor blends a base hue toward the muted slate by the tile's size share,
// so smaller tiles read dimmer while staying legible.
func dimColor(base string, share float64, th theme.Theme) string {
	return blend(th.MutedHex, base, intensity(share))
}

// intensity maps a 0..1 size share to a 0.6..1.0 vividness (sqrt so mid-sized
// items stay readable; the 0.6 floor keeps small tiles from vanishing).
func intensity(share float64) float64 { return 0.6 + 0.4*math.Sqrt(clamp01(share)) }

func shareOfParent(n *scan.Node) float64 {
	if n.Parent == nil || n.Parent.Disk <= 0 {
		return 1
	}
	return float64(n.Disk) / float64(n.Parent.Disk)
}

func selectedTile(tiles []Tile, selected int) (Tile, bool) {
	for _, t := range tiles {
		if t.Index == selected {
			return t, true
		}
	}
	return Tile{}, false
}

// drawTileLabel draws a single-line title (name + size · pct, degrading to fit)
// along the top of a top-level region, leaving the interior for the nested
// mosaic. Folders get a ▸ drill hint; the selected tile uses the accent color.
func drawTileLabel(c *Canvas, t Tile, sel bool, th theme.Theme, originX int, colorOf func(*scan.Node) string, selColor string) {
	innerW := t.W - 2
	if innerW < 2 || t.H < 3 {
		return
	}
	col := dimColor(colorOf(t.Node), shareOfParent(t.Node), th)
	if sel {
		col = selColor
	}

	name := t.Node.Name
	if t.Node.IsDir {
		name = "▸ " + name + "/"
	}
	size := HumanSize(t.Node.Disk)
	pct := percentOfParent(t.Node)
	label := truncateMiddle(name, innerW)
	for _, cand := range []string{
		fmt.Sprintf("%s  %s · %d%%", name, size, pct),
		fmt.Sprintf("%s  %s", name, size),
		name,
	} {
		if runewidth.StringWidth(cand) <= innerW {
			label = cand
			break
		}
	}
	lx := t.X + originX + 1 + centerPad(runewidth.StringWidth(label), innerW)
	c.SetText(lx, t.Y+1, label, col, "", true)
}

func percentOfParent(n *scan.Node) int {
	if n.Parent == nil || n.Parent.Disk <= 0 {
		return 0
	}
	return int(n.Disk * 100 / n.Parent.Disk)
}
