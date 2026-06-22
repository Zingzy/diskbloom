// Package ui is the Bubble Tea application: it owns app state, drives the
// asynchronous scan, and renders the treemap. It depends on scan (data),
// treemap/render (presentation), and theme (style) but those never depend back
// on it.
package ui

import (
	"context"

	"diskbloom/internal/render"
	"diskbloom/internal/scan"
	"diskbloom/internal/theme"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// Layout constants. The title occupies the top rows, the status bar the bottom
// row, and the treemap canvas fills everything between (its tile borders form
// the frame, so no extra border rows are subtracted).
const (
	titleHeight  = 2
	statusHeight = 1
)

type state int

const (
	stateScanning state = iota
	stateReady
	stateError
)

// Model is the root Bubble Tea model.
type Model struct {
	ctx     context.Context
	cancel  context.CancelFunc
	scanner scan.Scanner
	root    string // the path passed on the command line

	width, height int
	state         state
	err           error

	tree     *scan.Node // full scanned tree
	current  *scan.Node // node currently displayed
	selected int        // index into current.Children
	tiles    []render.Tile
	hidden   int

	progress    scan.Progress
	spinner     spinner.Model
	theme       theme.Theme
	keys        keyMap
	showHelp    bool
	showTree    bool            // dual-pane tree view alongside the treemap
	showLegend  bool            // extension color map in the tree pane
	fillMode    render.FillMode // tile texture: outline / hatch / shade
	legend      []render.LegendItem
	extColors   map[string]string                  // extension -> rank-assigned color (global)
	colorCache  map[*scan.Node]string              // memoized folder colors
	legendCache map[*scan.Node][]render.LegendItem // memoized per-folder legend (uncolored)
	treemapX    int                                // x-offset of the treemap within the content area (for mouse)

	confirm *confirmState // non-nil while the delete confirmation modal is open
	flash   string        // transient status message (cleared on next key)

	focusTree bool                // input focus is on the tree pane
	expanded  map[*scan.Node]bool // expanded folders in the tree pane
	treeSel   *scan.Node          // selected node while the tree is focused
}

// treeFocused reports whether the tree pane currently has input focus (only
// possible when it's actually on screen).
func (m Model) treeFocused() bool {
	if !m.focusTree {
		return false
	}
	treeW, _, _, _ := m.paneLayout()
	return treeW > 0
}

// focusedNode is the node the active pane has selected (the target of preview/
// delete and the tree's highlight).
func (m Model) focusedNode() *scan.Node {
	if m.treeFocused() {
		return m.treeSel
	}
	return m.selectedNode()
}

// mapSelIndex is the treemap tile to highlight: the direct selection when the
// map is focused, or the top-level ancestor of the tree's selection otherwise.
func (m Model) mapSelIndex() int {
	if m.treeFocused() {
		if i := directChildIndex(m.current, m.treeSel); i >= 0 {
			return i
		}
	}
	return m.selected
}

// selColor is the treemap's selection color: bright white when the map is
// focused, a dim accent when focus has moved to the tree pane.
func (m Model) selColor() string {
	if m.treeFocused() {
		return m.theme.AccentDimHex
	}
	return m.theme.SelectHex
}

// invalidate drops the per-node caches after the tree changes (e.g. a delete).
func (m *Model) invalidate() {
	m.colorCache = map[*scan.Node]string{}
	m.legendCache = map[*scan.Node][]render.LegendItem{}
}

// New builds the initial model for scanning the given root path.
func New(root string) Model {
	ctx, cancel := context.WithCancel(context.Background())

	th := theme.New()
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = th.Spinner

	return Model{
		ctx:         ctx,
		cancel:      cancel,
		scanner:     scan.New(scan.Options{Root: root}),
		root:        root,
		state:       stateScanning,
		spinner:     sp,
		theme:       th,
		keys:        defaultKeys(),
		showTree:    true,
		showLegend:  true,
		colorCache:  map[*scan.Node]string{},
		legendCache: map[*scan.Node][]render.LegendItem{},
		expanded:    map[*scan.Node]bool{},
	}
}

// paneLayout splits the content area into an optional tree pane (left) and the
// treemap (right), sharing one divider column. Returns the tree-pane width, the
// treemap's x-origin, the treemap width, and the shared height. The tree pane is
// hidden when disabled or when the window is too narrow.
func (m Model) paneLayout() (treeW, originX, mapW, h int) {
	w, h := m.contentSize()
	if !m.showTree || w < 64 {
		return 0, 0, w, h
	}
	treeW = min(max(w*38/100, 30), 52)
	if treeW > w/2 {
		treeW = w / 2
	}
	originX = treeW - 1 // overlap by one column so the borders fuse
	return treeW, originX, w - originX, h
}

// Init kicks off the scan, the progress ticker, and the spinner.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.scanCmd(), tickCmd(), m.spinner.Tick)
}

// contentSize returns the width and height available to the treemap canvas.
func (m Model) contentSize() (w, h int) {
	h = m.height - titleHeight - statusHeight
	if h < 0 {
		h = 0
	}
	return m.width, h
}

// relayout recomputes the treemap tiles for the current node and keeps the
// selection valid.
func (m *Model) relayout() {
	if m.current == nil {
		m.tiles, m.hidden, m.treemapX = nil, 0, 0
		return
	}
	_, originX, mapW, h := m.paneLayout()
	m.treemapX = originX
	m.tiles, m.hidden = render.Layout(m.current.Children, mapW, h)
	if m.showTree && m.showLegend {
		raw, ok := m.legendCache[m.current]
		if !ok {
			raw = render.ExtensionLegend(m.current, 8)
			if m.legendCache != nil {
				m.legendCache[m.current] = raw
			}
		}
		m.legend = make([]render.LegendItem, len(raw))
		copy(m.legend, raw)
		for i := range m.legend {
			m.legend[i].Color = m.extColor(m.legend[i].Ext)
		}
	} else {
		m.legend = nil
	}
	m.clampSelection()
}

// clampSelection ensures m.selected points at a visible tile, snapping to the
// first visible tile when it doesn't.
func (m *Model) clampSelection() {
	if len(m.tiles) == 0 {
		m.selected = -1
		return
	}
	for _, t := range m.tiles {
		if t.Index == m.selected {
			return
		}
	}
	m.selected = m.tiles[0].Index
}

// selectedNode returns the currently highlighted child, or nil.
func (m Model) selectedNode() *scan.Node {
	if m.current == nil || m.selected < 0 || m.selected >= len(m.current.Children) {
		return nil
	}
	return m.current.Children[m.selected]
}
