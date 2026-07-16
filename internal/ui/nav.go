package ui

import (
	"github.com/Zingzy/diskbloom/internal/render"
	"github.com/Zingzy/diskbloom/internal/scan"

	tea "charm.land/bubbletea/v2"
)

type direction int

const (
	dirUp direction = iota
	dirDown
	dirLeft
	dirRight
)

// move shifts the selection to the neighboring tile in the given direction,
// choosing the candidate with the greatest shared edge (then the nearest). This
// spatial scheme feels natural on a 2D treemap, unlike linear index stepping.
func (m *Model) move(d direction) {
	cur, ok := m.tileByIndex(m.selected)
	if !ok {
		if len(m.tiles) > 0 {
			m.selected = m.tiles[0].Index
		}
		return
	}

	best := -1
	bestOverlap := 0
	bestDist := 1 << 30
	for _, t := range m.tiles {
		if t.Index == cur.Index {
			continue
		}
		var overlap, dist int
		switch d {
		case dirRight:
			if centerX(t) <= centerX(cur) {
				continue
			}
			overlap, dist = vOverlap(cur, t), t.X-cur.X
		case dirLeft:
			if centerX(t) >= centerX(cur) {
				continue
			}
			overlap, dist = vOverlap(cur, t), cur.X-t.X
		case dirDown:
			if centerY(t) <= centerY(cur) {
				continue
			}
			overlap, dist = hOverlap(cur, t), t.Y-cur.Y
		case dirUp:
			if centerY(t) >= centerY(cur) {
				continue
			}
			overlap, dist = hOverlap(cur, t), cur.Y-t.Y
		}
		if overlap <= 0 {
			continue
		}
		if overlap > bestOverlap || (overlap == bestOverlap && dist < bestDist) {
			best, bestOverlap, bestDist = t.Index, overlap, dist
		}
	}
	if best >= 0 {
		m.selected = best
	}
}

// drillIn descends into the selected directory when it has children.
func (m *Model) drillIn() {
	n := m.selectedNode()
	if n == nil || !n.IsDir || len(n.Children) == 0 {
		return
	}
	m.current = n
	m.selected = 0
	m.relayout()
}

// ascend moves to the parent directory, re-selecting the node we came from.
func (m *Model) ascend() {
	if m.current == nil || m.current.Parent == nil {
		return
	}
	child := m.current
	m.current = m.current.Parent
	m.selected = indexOf(m.current.Children, child)
	m.relayout()
}

func (m Model) tileByIndex(i int) (render.Tile, bool) {
	for _, t := range m.tiles {
		if t.Index == i {
			return t, true
		}
	}
	return render.Tile{}, false
}

// tileAt returns the tile covering canvas-local coordinates (x, y).
func (m Model) tileAt(x, y int) (render.Tile, bool) {
	for _, t := range m.tiles {
		if x >= t.X && x < t.X+t.W && y >= t.Y && y < t.Y+t.H {
			return t, true
		}
	}
	return render.Tile{}, false
}

func centerX(t render.Tile) float64 { return float64(t.X) + float64(t.W)/2 }
func centerY(t render.Tile) float64 { return float64(t.Y) + float64(t.H)/2 }

func vOverlap(a, b render.Tile) int { return overlap1D(a.Y, a.H, b.Y, b.H) }
func hOverlap(a, b render.Tile) int { return overlap1D(a.X, a.W, b.X, b.W) }

func overlap1D(p1, l1, p2, l2 int) int {
	lo := max(p1, p2)
	hi := min(p1+l1, p2+l2)
	if hi > lo {
		return hi - lo
	}
	return 0
}

func indexOf(ns []*scan.Node, target *scan.Node) int {
	for i, n := range ns {
		if n == target {
			return i
		}
	}
	return 0
}

func indexOfNode(ns []*scan.Node, target *scan.Node) int {
	for i, n := range ns {
		if n == target {
			return i
		}
	}
	return -1
}

// directChildIndex returns the index, among current's children, of the one that
// is node or an ancestor of node — so a deep tree selection still maps to a
// top-level treemap region. Returns -1 if node isn't under current.
func directChildIndex(current, node *scan.Node) int {
	if current == nil || node == nil {
		return -1
	}
	for n := node; n != nil; n = n.Parent {
		if n.Parent == current {
			return indexOf(current.Children, n)
		}
	}
	return -1
}

// --- Tree-pane navigation (active when the tree is focused) ---

// toggleFocus flips input focus between the treemap and the tree pane, syncing
// the two selections across the switch.
func (m *Model) toggleFocus() {
	if treeW, _, _, _ := m.paneLayout(); treeW == 0 {
		m.focusTree = false // no tree pane to focus
		return
	}
	m.focusTree = !m.focusTree
	if m.focusTree {
		if m.treeSel == nil || directChildIndex(m.current, m.treeSel) < 0 {
			if m.treeSel = m.selectedNode(); m.treeSel == nil && len(m.current.Children) > 0 {
				m.treeSel = m.current.Children[0]
			}
		}
	} else if i := directChildIndex(m.current, m.treeSel); i >= 0 {
		m.selected = i
	}
}

// treeMove steps the tree selection by delta through the visible rows.
func (m *Model) treeMove(delta int) {
	nodes := render.VisibleTree(m.current, m.treeSel, m.expanded, false)
	if len(nodes) == 0 {
		return
	}
	i := indexOfNode(nodes, m.treeSel)
	switch {
	case i < 0:
		i = 0
	default:
		i = min(max(i+delta, 0), len(nodes)-1)
	}
	m.treeSel = nodes[i]
}

// treeExpand opens the selected folder, or steps into it if already open.
func (m *Model) treeExpand() {
	n := m.treeSel
	if n == nil || !n.IsDir || len(n.Children) == 0 {
		return
	}
	if !m.expanded[n] {
		m.expanded[n] = true
		return
	}
	m.treeSel = n.Children[0]
}

// treeCollapse closes the selected folder, or moves up to its parent.
func (m *Model) treeCollapse() {
	n := m.treeSel
	if n == nil {
		return
	}
	if n.IsDir && m.expanded[n] {
		delete(m.expanded, n)
		return
	}
	if n.Parent != nil && n.Parent != m.current {
		m.treeSel = n.Parent
	}
}

// treeActivate opens the tree selection: drill the treemap into a folder, or
// launch a file in its default app.
func (m *Model) treeActivate() tea.Cmd {
	n := m.treeSel
	if n == nil {
		return nil
	}
	if n.IsDir && len(n.Children) > 0 {
		m.current = n
		m.selected = 0
		m.treeSel = nil
		m.relayout()
		if len(m.current.Children) > 0 {
			m.treeSel = m.current.Children[0]
		}
		return nil
	}
	return openCmd(n.Path())
}
