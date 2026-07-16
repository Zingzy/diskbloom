package ui

import (
	"testing"

	"github.com/Zingzy/diskbloom/internal/render"
)

func readyModel(t *testing.T) Model {
	t.Helper()
	m := New("/Users/zingzy/demo")
	m.width, m.height = 100, 32
	model, _ := m.onScanDone(scanDoneMsg{tree: sampleTree()})
	return model.(Model)
}

func TestTreeFocusNav(t *testing.T) {
	m := readyModel(t)
	m.toggleFocus()
	if !m.treeFocused() {
		t.Fatal("expected tree focus after toggle")
	}
	first := m.current.Children[0]
	if m.treeSel != first {
		t.Fatalf("treeSel = %v, want first child", m.treeSel)
	}

	// expand the selected folder → its children become visible rows
	m.treeExpand()
	if !m.expanded[first] {
		t.Error("expand should mark the folder open")
	}
	if vis := render.VisibleTree(m.current, m.treeSel, m.expanded, false); len(vis) <= len(m.current.Children) {
		t.Error("expanding should add descendant rows")
	}

	// step into the expanded folder
	m.treeMove(1)
	if m.treeSel == first {
		t.Error("treeMove should advance the selection")
	}

	// collapse it again
	m.treeSel = first
	m.treeCollapse()
	if m.expanded[first] {
		t.Error("collapse should clear the open flag")
	}

	// back to the map; selection stays in sync
	m.toggleFocus()
	if m.treeFocused() {
		t.Error("expected map focus after second toggle")
	}
}

func TestTreeActivateDrills(t *testing.T) {
	m := readyModel(t)
	m.toggleFocus()
	folder := m.current.Children[0] // node_modules (has children)
	m.treeSel = folder
	m.treeActivate()
	if m.current != folder {
		t.Errorf("treeActivate should drill into the folder; current = %q", m.current.Name)
	}
}
