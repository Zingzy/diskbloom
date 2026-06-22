package ui

import (
	"context"
	"fmt"

	"diskbloom/internal/render"
	"diskbloom/internal/scan"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// Update is the central message dispatcher.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.relayout()
		return m, nil

	case tickMsg:
		if m.state == stateScanning {
			m.progress = m.scanner.Progress()
			return m, tickCmd()
		}
		return m, nil

	case scanDoneMsg:
		return m.onScanDone(msg)

	case deleteDoneMsg:
		return m.onDeleteDone(msg)

	case tea.KeyPressMsg:
		if m.confirm != nil {
			return m.onConfirmKey(msg)
		}
		m.flash = "" // any key dismisses a transient message
		return m.onKey(msg)

	case tea.MouseClickMsg:
		return m.onMouse(msg)

	case tea.MouseWheelMsg:
		return m.onWheel(msg)
	}

	// Let the spinner advance while scanning.
	if m.state == stateScanning {
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) onScanDone(msg scanDoneMsg) (tea.Model, tea.Cmd) {
	if msg.tree == nil {
		m.state = stateError
		m.err = msg.err
		return m, nil
	}
	m.tree = msg.tree
	m.current = msg.tree
	m.selected = 0
	m.state = stateReady
	m.confirm, m.flash = nil, ""
	m.focusTree, m.treeSel = false, nil
	m.expanded = map[*scan.Node]bool{}
	m.colorCache = map[*scan.Node]string{}
	m.legendCache = map[*scan.Node][]render.LegendItem{}
	m.extColors = buildExtColors(msg.tree)
	m.relayout()
	return m, nil
}

func (m Model) onKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		m.cancel()
		return m, tea.Quit
	case key.Matches(msg, m.keys.Help):
		m.showHelp = !m.showHelp
		return m, nil
	case key.Matches(msg, m.keys.Rescan):
		return m.restartScan()
	case key.Matches(msg, m.keys.Tree):
		m.showTree = !m.showTree
		if !m.showTree {
			m.focusTree = false
		}
		m.relayout()
		return m, nil
	case key.Matches(msg, m.keys.Fill):
		m.fillMode = m.fillMode.Next()
		return m, nil
	case key.Matches(msg, m.keys.Legend):
		m.showLegend = !m.showLegend
		m.relayout()
		return m, nil
	}

	if m.state != stateReady {
		return m, nil
	}
	if key.Matches(msg, m.keys.Focus) {
		m.toggleFocus()
		return m, nil
	}
	if m.treeFocused() {
		return m.onTreeKey(msg)
	}
	return m.onMapKey(msg)
}

// onMapKey handles navigation when the treemap is focused.
func (m Model) onMapKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		m.move(dirUp)
	case key.Matches(msg, m.keys.Down):
		m.move(dirDown)
	case key.Matches(msg, m.keys.Left):
		m.move(dirLeft)
	case key.Matches(msg, m.keys.Right):
		m.move(dirRight)
	case key.Matches(msg, m.keys.Enter):
		return m, m.activate()
	case key.Matches(msg, m.keys.Back):
		m.ascend()
	case key.Matches(msg, m.keys.Preview):
		if n := m.selectedNode(); n != nil {
			return m, previewCmd(n.Path())
		}
	case key.Matches(msg, m.keys.Delete):
		if n := m.selectedNode(); n != nil {
			m.confirm = &confirmState{node: n}
		}
	}
	return m, nil
}

// onTreeKey handles navigation when the tree pane is focused: ↑/↓ move, → expand
// (or step in), ← collapse (or step out), enter opens, esc goes up a level.
func (m Model) onTreeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		m.treeMove(-1)
	case key.Matches(msg, m.keys.Down):
		m.treeMove(1)
	case key.Matches(msg, m.keys.Right):
		m.treeExpand()
	case key.Matches(msg, m.keys.Left):
		m.treeCollapse()
	case key.Matches(msg, m.keys.Enter):
		return m, m.treeActivate()
	case key.Matches(msg, m.keys.Back):
		m.ascend()
		m.treeSel = m.selectedNode()
	case key.Matches(msg, m.keys.Preview):
		if n := m.focusedNode(); n != nil {
			return m, previewCmd(n.Path())
		}
	case key.Matches(msg, m.keys.Delete):
		if n := m.focusedNode(); n != nil {
			m.confirm = &confirmState{node: n}
		}
	}
	return m, nil
}

// onConfirmKey drives the delete confirmation modal: enter trashes (recoverable),
// shift+enter deletes permanently (always needs the phrase typed). The phrase is
// the short word "delete" so long file names don't have to be retyped.
func (m Model) onConfirmKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	cs := m.confirm
	if cs.busy {
		return m, nil // ignore input while the delete is running
	}

	switch msg.String() {
	case "esc", "ctrl+c":
		m.confirm = nil
		return m, nil
	case "shift+enter": // permanent — always requires the phrase
		if cs.confirmed() {
			cs.busy = true
			return m, deleteCmd(cs.node, true)
		}
		return m, nil
	case "enter": // trash — small items confirm immediately, large need the phrase
		if !cs.needsType() || cs.confirmed() {
			cs.busy = true
			return m, deleteCmd(cs.node, false)
		}
		return m, nil
	case "backspace":
		if n := len(cs.typed); n > 0 {
			cs.typed = cs.typed[:n-1]
		}
		return m, nil
	}

	// Quick keys for small items (no phrase needed to trash).
	if !cs.needsType() {
		switch msg.String() {
		case "y", "Y":
			cs.busy = true
			return m, deleteCmd(cs.node, false)
		case "n", "N":
			m.confirm = nil
			return m, nil
		}
	}

	if msg.Text != "" { // printable input → the confirmation phrase
		cs.typed += msg.Text
	}
	return m, nil
}

func (m Model) onDeleteDone(msg deleteDoneMsg) (tea.Model, tea.Cmd) {
	m.confirm = nil
	if msg.err != nil {
		m.flash = "✦ delete failed: " + msg.err.Error()
		return m, nil
	}
	name, freed := msg.node.Name, msg.node.Disk
	msg.node.Remove()
	m.invalidate()
	m.extColors = buildExtColors(m.tree)
	m.relayout()
	m.treeSel = m.selectedNode() // the deleted node (and any stale ref) is gone
	verb := "Moved to Trash"
	if msg.permanent {
		verb = "Deleted"
	}
	m.flash = fmt.Sprintf("✦ %s %s · freed %s", verb, name, render.HumanSize(freed))
	return m, nil
}

// activate opens the selection: drill into a non-empty folder, otherwise launch
// the file (or empty folder) in its default application.
func (m *Model) activate() tea.Cmd {
	n := m.selectedNode()
	if n == nil {
		return nil
	}
	if n.IsDir && len(n.Children) > 0 {
		m.drillIn()
		return nil
	}
	return openCmd(n.Path())
}

func (m Model) onMouse(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if m.state != stateReady {
		return m, nil
	}
	if msg.Button != tea.MouseLeft {
		return m, nil
	}
	// Translate screen coordinates into the treemap canvas, which begins below
	// the title and to the right of the tree pane.
	x, y := msg.X-m.treemapX, msg.Y-titleHeight
	t, ok := m.tileAt(x, y)
	if !ok {
		return m, nil
	}
	if t.Index == m.selected {
		return m, m.activate() // click an already-selected item to open it
	}
	m.selected = t.Index
	return m, nil
}

// onWheel scrolls the pane under the cursor (trackpad two-finger / mouse wheel):
// the tree pane steps its selection (focusing it), the treemap moves up/down.
func (m Model) onWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	if m.state != stateReady {
		return m, nil
	}
	delta := 0
	switch msg.Button {
	case tea.MouseWheelUp:
		delta = -1
	case tea.MouseWheelDown:
		delta = 1
	default:
		return m, nil
	}

	if treeW, _, _, _ := m.paneLayout(); treeW > 0 && msg.X < treeW {
		if !m.focusTree {
			m.toggleFocus() // scrolling the tree focuses it
		}
		m.treeMove(delta)
		return m, nil
	}

	if m.focusTree {
		m.toggleFocus() // scrolling the map returns focus to it
	}
	if delta < 0 {
		m.move(dirUp)
	} else {
		m.move(dirDown)
	}
	return m, nil
}

func (m Model) restartScan() (tea.Model, tea.Cmd) {
	m.cancel()
	ctx, cancel := context.WithCancel(context.Background())
	m.ctx, m.cancel = ctx, cancel
	m.scanner = scan.New(scan.Options{Root: m.root})
	m.state = stateScanning
	m.tree, m.current, m.tiles = nil, nil, nil
	m.selected = 0
	m.progress = scan.Progress{}
	m.colorCache = map[*scan.Node]string{}
	m.extColors = nil
	m.confirm, m.flash = nil, ""
	m.focusTree, m.treeSel = false, nil
	m.expanded = map[*scan.Node]bool{}
	return m, tea.Batch(m.scanCmd(), tickCmd(), m.spinner.Tick)
}
