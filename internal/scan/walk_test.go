package scan

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanAggregates(t *testing.T) {
	root := t.TempDir()
	// root/a.txt (1000B), root/sub/b.txt (2000B), root/sub/c.txt (500B)
	write(t, filepath.Join(root, "a.txt"), 1000)
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "sub", "b.txt"), 2000)
	write(t, filepath.Join(root, "sub", "c.txt"), 500)

	tree, err := New(Options{Root: root}).Scan(context.Background())
	if err != nil {
		t.Fatalf("scan: %v", err)
	}

	if !tree.IsDir {
		t.Fatal("root should be a directory")
	}
	if tree.Items != 3 {
		t.Errorf("root items = %d, want 3", tree.Items)
	}
	if tree.Size != 3500 {
		t.Errorf("root logical size = %d, want 3500", tree.Size)
	}
	if tree.Disk < tree.Size {
		t.Errorf("disk %d should be >= logical %d (block rounding)", tree.Disk, tree.Size)
	}
	// Children are sorted by disk descending; "sub" (2500B) must come first.
	if len(tree.Children) != 2 || tree.Children[0].Name != "sub" {
		t.Fatalf("expected 'sub' first, got %+v", names(tree.Children))
	}
	if got := tree.Children[0].Items; got != 2 {
		t.Errorf("sub items = %d, want 2", got)
	}
}

func TestScanSingleFileRoot(t *testing.T) {
	root := t.TempDir()
	f := filepath.Join(root, "only.bin")
	write(t, f, 42)

	tree, err := New(Options{Root: f}).Scan(context.Background())
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if tree.IsDir || tree.Size != 42 || tree.Items != 1 {
		t.Errorf("single-file root = %+v", tree)
	}
}

func write(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.WriteFile(path, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

func names(ns []*Node) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = n.Name
	}
	return out
}
