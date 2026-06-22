package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestKeyMatchesRuntime confirms bubbles/v2 key.Matches fires on a real v2
// KeyPressMsg routed through Update (the migration's riskiest seam).
func TestKeyMatchesRuntime(t *testing.T) {
	m := readyModel(t)

	// 't' toggles the tree pane (printable key).
	before := m.showTree
	model, _ := m.Update(tea.KeyPressMsg{Code: 't', Text: "t"})
	if got := model.(Model); got.showTree == before {
		t.Error("'t' did not toggle the tree pane — key.Matches not firing")
	}

	// 'tab' moves focus to the tree pane (special key).
	model2, _ := readyModel(t).Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if !model2.(Model).treeFocused() {
		t.Error("tab did not focus the tree pane")
	}
}

// TestWheelScroll confirms two-finger / wheel scroll over the tree pane focuses
// it and moves its selection.
func TestWheelScroll(t *testing.T) {
	m := readyModel(t) // 100 wide → tree pane visible, map focused
	model, _ := m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown, X: 4, Y: 4})
	got := model.(Model)
	if !got.treeFocused() {
		t.Error("scrolling over the tree pane should focus it")
	}
	if got.treeSel == nil {
		t.Error("scrolling the tree should set a selection")
	}
}
