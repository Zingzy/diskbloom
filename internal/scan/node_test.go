package scan

import "testing"

func TestRemoveReaggregates(t *testing.T) {
	root := &Node{Name: "root", IsDir: true}
	a := &Node{Name: "a", Disk: 100, Size: 100, Items: 1, Parent: root}
	sub := &Node{Name: "sub", IsDir: true, Parent: root}
	b := &Node{Name: "b", Disk: 200, Size: 200, Items: 1, Parent: sub}
	c := &Node{Name: "c", Disk: 50, Size: 50, Items: 1, Parent: sub}
	sub.Children = []*Node{b, c}
	sub.Disk, sub.Size, sub.Items = 250, 250, 2
	root.Children = []*Node{a, sub}
	root.Disk, root.Size, root.Items = 350, 350, 3

	b.Remove()

	if sub.Disk != 50 || sub.Items != 1 {
		t.Errorf("sub after removing b: disk=%d items=%d, want 50/1", sub.Disk, sub.Items)
	}
	if root.Disk != 150 || root.Items != 2 {
		t.Errorf("root after removing b: disk=%d items=%d, want 150/2", root.Disk, root.Items)
	}
	if len(sub.Children) != 1 || sub.Children[0] != c {
		t.Errorf("sub.Children = %v, want [c]", names(sub.Children))
	}
	if b.Parent != nil {
		t.Error("removed node should have nil Parent")
	}
}

func TestRemoveRootIsNoop(t *testing.T) {
	root := &Node{Name: "root", IsDir: true, Disk: 10}
	root.Remove()
	if root.Disk != 10 {
		t.Error("removing the root should be a no-op")
	}
}
