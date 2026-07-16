package ui

import (
	"strings"
	"testing"

	"github.com/Zingzy/diskbloom/internal/scan"
)

func TestConfirmTiers(t *testing.T) {
	small := &scan.Node{Name: "a.txt", Disk: 100, Items: 1}
	big := &scan.Node{Name: "big", Disk: 2 << 30, Items: 5}
	many := &scan.Node{Name: "many", Disk: 100, Items: 5000}

	if (&confirmState{node: small}).needsType() {
		t.Error("small item should not need the phrase to trash")
	}
	if !(&confirmState{node: big}).needsType() {
		t.Error("large (>1GiB) item should need the phrase")
	}
	if !(&confirmState{node: many}).needsType() {
		t.Error("many-file item should need the phrase")
	}

	cs := &confirmState{node: small}
	for _, ok := range []string{"delete", "Delete", " delete "} {
		cs.typed = ok
		if !cs.confirmed() {
			t.Errorf("typed %q should confirm", ok)
		}
	}
	for _, bad := range []string{"", "a.txt", "del", "node_modules"} {
		cs.typed = bad
		if cs.confirmed() {
			t.Errorf("typed %q should not confirm", bad)
		}
	}
}

func TestOnDeleteDoneUpdatesTree(t *testing.T) {
	m := New("/demo")
	m.width, m.height = 100, 32
	model, _ := m.onScanDone(scanDoneMsg{tree: sampleTree()})
	m = model.(Model)

	target := m.current.Children[0] // largest child
	rootBefore := m.current.Disk

	res, _ := m.onDeleteDone(deleteDoneMsg{node: target, permanent: false})
	m = res.(Model)

	if m.current.Disk != rootBefore-target.Disk {
		t.Errorf("root disk = %d, want %d", m.current.Disk, rootBefore-target.Disk)
	}
	for _, c := range m.current.Children {
		if c == target {
			t.Error("deleted node still present in children")
		}
	}
	if m.confirm != nil {
		t.Error("modal should be closed after delete")
	}
	if m.flash == "" {
		t.Error("a confirmation flash should be set")
	}
}

func TestConfirmModalRenders(t *testing.T) {
	m := New("/demo")
	m.width, m.height = 100, 32
	model, _ := m.onScanDone(scanDoneMsg{tree: sampleTree()})
	m = model.(Model)
	m.confirm = &confirmState{node: m.current.Children[0]}
	out := ansi.ReplaceAllString(m.View().Content, "")
	for _, want := range []string{"Delete", `type`, "delete", "shift+enter"} {
		if !strings.Contains(out, want) {
			t.Errorf("dialog missing %q:\n%s", want, out)
		}
	}
}
