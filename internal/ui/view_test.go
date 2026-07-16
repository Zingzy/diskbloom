package ui

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Zingzy/diskbloom/internal/scan"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func file(name string, kb int64) *scan.Node {
	return &scan.Node{Name: name, Disk: kb * 1024, Size: kb * 1024, Items: 1}
}

func dir(name string, children ...*scan.Node) *scan.Node {
	n := &scan.Node{Name: name, IsDir: true, Children: children}
	for _, c := range children {
		c.Parent = n
		n.Disk += c.Disk
		n.Size += c.Size
		n.Items += c.Items
	}
	sort.Slice(n.Children, func(i, j int) bool { return n.Children[i].Disk > n.Children[j].Disk })
	return n
}

func sampleTree() *scan.Node {
	return dir("/Users/zingzy/demo",
		dir("node_modules",
			dir("react", file("react.js", 4200), file("react-dom.js", 3000)),
			file("typescript.js", 9000),
			file("lodash.js", 3100)),
		dir("Videos", file("trip.mp4", 12000), file("demo.mov", 6400)),
		file("dataset.zip", 5200),
		file("photo.png", 1800),
		dir("src",
			file("main.go", 40), file("model.go", 22), file("view.go", 31)),
		file("README.md", 6),
		file("notes.txt", 3),
	)
}

func renderAt(t *testing.T, w, h int) string {
	t.Helper()
	m := New("/Users/zingzy/demo")
	m.width, m.height = w, h
	model, _ := m.onScanDone(scanDoneMsg{tree: sampleTree()})
	return model.(Model).View().Content
}

func TestViewDimensions(t *testing.T) {
	const w, h = 100, 32
	out := renderAt(t, w, h)
	plain := ansi.ReplaceAllString(out, "")
	lines := strings.Split(plain, "\n")
	if len(lines) != h {
		t.Errorf("view has %d lines, want %d", len(lines), h)
	}
}

// TestViewVisual prints the treemap so it can be eyeballed with `go test -v`.
func TestViewVisual(t *testing.T) {
	out := renderAt(t, 100, 32)
	plain := ansi.ReplaceAllString(out, "")
	t.Logf("\n%s", plain)
}
