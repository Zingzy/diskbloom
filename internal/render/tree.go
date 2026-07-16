package render

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Zingzy/diskbloom/internal/scan"
	"github.com/Zingzy/diskbloom/internal/theme"
)

// treeRow is one flattened line of the tree pane.
type treeRow struct {
	node     *scan.Node
	total    int64 // parent total, for the percentage
	indent   int
	selected bool
	child    bool // an indented descendant (depth > 0)
	open     bool // an expanded folder (▾ vs ▸)
}

// DrawTreePane renders a WizTree-style detail panel for current: a sorted list
// of its children with size bars and percentages, with the selected folder
// expanded one level so you can peek inside it. Returns a framed string of the
// given size.
func DrawTreePane(c *Canvas, x0, width, height int, current, sel *scan.Node, expanded map[*scan.Node]bool, autoExpand, focused bool, legend []LegendItem, colorOf func(*scan.Node) string, th theme.Theme) {
	frame := th.BorderHex
	if focused {
		frame = th.SelectHex // the focus indicator travels to the active pane
	}
	c.DrawHeavyBox(x0, 0, width, height, frame)

	if current != nil {
		dot := ""
		hcol := th.AccentHex
		if focused {
			dot, hcol = "● ", th.SelectHex
		}
		header := " " + dot + filepath.Base(current.Name) + " "
		c.SetText(x0+2, 0, truncateMiddle(header, width-4), hcol, "", true)
	}
	innerW := width - 4

	// Reserve bottom rows for the legend, but keep at least a few tree rows.
	legendH := 0
	if len(legend) > 0 {
		legendH = len(legend) + 1 // +1 for the divider
		if maxLegend := height - 2 - 4; legendH > maxLegend {
			legendH = maxLegend
		}
		if legendH < 2 {
			legendH = 0
		}
	}
	treeBottom := height - 2 - legendH // last usable tree row (inclusive)

	if rows, selRow := flattenTree(current, sel, expanded, autoExpand); treeBottom >= 1 && len(rows) > 0 {
		start := scrollStart(selRow, treeBottom, len(rows))
		y := 1
		for _, r := range rows[start:] {
			if y > treeBottom {
				break
			}
			drawTreeRow(c, x0+2, y, innerW, r, colorOf, th)
			y++
		}
	}

	if legendH > 0 {
		drawLegend(c, x0, width, treeBottom+1, legend, th)
	}
}

// LegendItem is one row of the extension color map.
type LegendItem struct {
	Ext   string
	Disk  int64
	Color string
}

// ExtensionLegend aggregates the bytes-on-disk of every file beneath node by
// extension and returns the top entries (plus an "other" bucket). Colors are
// filled in by the caller so they match the treemap exactly.
func ExtensionLegend(node *scan.Node, max int) []LegendItem {
	if node == nil {
		return nil
	}
	sums := map[string]int64{}
	var walk func(n *scan.Node)
	walk = func(n *scan.Node) {
		for _, ch := range n.Children {
			if ch.IsDir {
				walk(ch)
				continue
			}
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(ch.Name), "."))
			if ext == "" {
				ext = "—"
			}
			sums[ext] += ch.Disk
		}
	}
	walk(node)

	items := make([]LegendItem, 0, len(sums))
	for e, d := range sums {
		items = append(items, LegendItem{Ext: e, Disk: d})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Disk != items[j].Disk {
			return items[i].Disk > items[j].Disk
		}
		return items[i].Ext < items[j].Ext
	})
	if len(items) > max {
		var other int64
		for _, it := range items[max:] {
			other += it.Disk
		}
		items = items[:max]
		if other > 0 {
			items = append(items, LegendItem{Ext: "other", Disk: other})
		}
	}
	return items
}

func drawLegend(c *Canvas, x0, width, dividerY int, legend []LegendItem, th theme.Theme) {
	// Divider line (heavy, to fuse with the heavy pane frame as ┣ ┫).
	c.addBox(x0, dividerY, dirRight, th.BorderHex, true)
	for x := x0 + 1; x < x0+width-1; x++ {
		c.addBox(x, dividerY, dirLeft|dirRight, th.BorderHex, true)
	}
	c.addBox(x0+width-1, dividerY, dirLeft, th.BorderHex, true)
	c.SetText(x0+2, dividerY, " types ", th.AccentHex, "", true)

	var total int64
	for _, it := range legend {
		total += it.Disk
	}
	innerW := width - 4
	for i, it := range legend {
		drawLegendRow(c, x0+2, dividerY+1+i, innerW, it, total)
	}
}

func drawLegendRow(c *Canvas, x, y, w int, it LegendItem, total int64) {
	pct := 0
	if total > 0 {
		pct = int(it.Disk * 100 / total)
	}
	const rightW = 13 // "%8s %3d%%"
	leftW := w - 2 - rightW
	if leftW < 1 {
		leftW = 1
	}
	name := "." + it.Ext
	if it.Ext == "other" || it.Ext == "—" {
		name = it.Ext
	}
	c.SetText(x, y, "■ ", it.Color, "", false)
	c.SetText(x+2, y, truncateMiddle(name, leftW), theme.Fg, "", false)
	c.SetText(x+w-rightW, y, fmt.Sprintf("%8s %3d%%", HumanSize(it.Disk), pct), theme.Dim, "", false)
}

// flattenTree builds the visible rows of an expandable tree rooted at current,
// recursing into any folder that is in the expanded set (or, when autoExpand is
// set, the selected folder — the treemap-focused preview). It reports the row
// index of the selected node.
func flattenTree(current, sel *scan.Node, expanded map[*scan.Node]bool, autoExpand bool) (rows []treeRow, selRow int) {
	if current == nil {
		return nil, 0
	}
	var add func(nodes []*scan.Node, parentTotal int64, depth int)
	add = func(nodes []*scan.Node, parentTotal int64, depth int) {
		for _, ch := range nodes {
			isSel := ch == sel
			if isSel {
				selRow = len(rows)
			}
			open := ch.IsDir && len(ch.Children) > 0 && (expanded[ch] || (autoExpand && isSel))
			rows = append(rows, treeRow{
				node: ch, total: parentTotal, indent: depth,
				selected: isSel, child: depth > 0, open: open,
			})
			if open {
				add(ch.Children, ch.Disk, depth+1)
			}
		}
	}
	add(current.Children, current.Disk, 0)
	return rows, selRow
}

// VisibleTree returns the nodes shown by the tree pane, in display order, so the
// UI can step selection through them.
func VisibleTree(current, sel *scan.Node, expanded map[*scan.Node]bool, autoExpand bool) []*scan.Node {
	rows, _ := flattenTree(current, sel, expanded, autoExpand)
	out := make([]*scan.Node, len(rows))
	for i, r := range rows {
		out[i] = r.node
	}
	return out
}

// scrollStart keeps the selected row within the visible window.
func scrollStart(selRow, visible, total int) int {
	if total <= visible {
		return 0
	}
	start := 0
	if selRow >= visible {
		start = selRow - visible + 1
	}
	if start+visible > total {
		start = total - visible
	}
	return start
}

func drawTreeRow(c *Canvas, x, y, w int, r treeRow, colorOf func(*scan.Node) string, th theme.Theme) {
	col := treeNodeColor(r.node, r.total, th, colorOf)
	if r.child {
		col = blend(th.MutedHex, col, 0.65) // indented children recede
	}
	nameCol, bold := col, r.node.IsDir
	if r.selected {
		nameCol, bold = th.SelectHex, true
	}

	// Choose how much of the size/bar/percent suffix fits.
	const fullW, midW = 20, 13
	tier, rightW := 0, 0
	switch {
	case w-fullW >= 14:
		tier, rightW = 2, fullW
	case w-midW >= 10:
		tier, rightW = 1, midW
	}
	leftW := w - rightW

	// Left: marker, indent, glyph, name.
	marker := " "
	if r.selected {
		marker = "►"
	}
	glyph := "·"
	if r.node.IsDir {
		glyph = "▸"
		if r.open {
			glyph = "▾"
		}
	}
	name := r.node.Name
	if r.node.IsDir {
		name += "/"
	}
	cx := x
	c.SetText(cx, y, marker, th.SelectHex, "", false)
	cx += 1 + r.indent*2
	c.SetText(cx, y, glyph+" ", nameCol, "", false)
	cx += 2
	nameW := x + leftW - cx
	if nameW < 1 {
		nameW = 1
	}
	c.SetText(cx, y, truncateMiddle(name, nameW), nameCol, "", bold)

	if tier == 0 {
		return
	}

	// Right: right-aligned size [+ bar] + percentage.
	pct := 0
	if r.total > 0 {
		pct = int(r.node.Disk * 100 / r.total)
	}
	rx := x + w - rightW
	c.SetText(rx, y, fmt.Sprintf("%8s ", HumanSize(r.node.Disk)), col, "", false)
	rx += 9
	if tier == 2 {
		const barW = 6
		filled := pct * barW / 100
		for i := 0; i < barW; i++ {
			ch, bc := "░", th.MutedHex
			if i < filled {
				ch, bc = "█", col
			}
			c.SetText(rx, y, ch, bc, "", false)
			rx++
		}
	}
	c.SetText(rx, y, fmt.Sprintf(" %3d%%", pct), col, "", false)
}

// treeNodeColor mirrors the treemap's hue+intensity scheme so the two panes
// agree visually.
func treeNodeColor(n *scan.Node, total int64, th theme.Theme, colorOf func(*scan.Node) string) string {
	share := 1.0
	if total > 0 {
		share = float64(n.Disk) / float64(total)
	}
	return dimColor(colorOf(n), share, th)
}
