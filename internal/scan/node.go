package scan

import (
	"path/filepath"
	"sort"
)

// Node is one entry in the scanned filesystem tree. Sizes are aggregated:
// for a directory, Size/Disk/Items are the totals of everything beneath it.
type Node struct {
	Name     string // base name (the root node holds its full path)
	Size     int64  // logical (apparent) size in bytes
	Disk     int64  // on-disk allocated size in bytes (WizTree "Allocated")
	Items    int64  // number of files in this subtree
	IsDir    bool
	Hardlink bool // a subsequent hard link whose bytes were counted elsewhere
	ReadErr  bool // directory could not be read (e.g. permission denied)

	Parent   *Node
	Children []*Node
}

// addChild links c under n. Not safe for concurrent use; callers serialize it.
func (n *Node) addChild(c *Node) {
	c.Parent = n
	n.Children = append(n.Children, c)
}

// finalize aggregates child totals into n and sorts children by size
// descending. Call once, after all children have been added.
func (n *Node) finalize() {
	for _, c := range n.Children {
		n.Size += c.Size
		n.Disk += c.Disk
		n.Items += c.Items
	}
	sort.Slice(n.Children, func(i, j int) bool {
		a, b := n.Children[i], n.Children[j]
		if a.Disk != b.Disk {
			return a.Disk > b.Disk
		}
		return a.Name < b.Name
	})
}

// Remove detaches n from its parent and subtracts its totals (Size/Disk/Items)
// from every ancestor, keeping the tree consistent after a delete without a
// rescan. It is a no-op for the root.
func (n *Node) Remove() {
	p := n.Parent
	if p == nil {
		return
	}
	for i, c := range p.Children {
		if c == n {
			p.Children = append(p.Children[:i], p.Children[i+1:]...)
			break
		}
	}
	for a := p; a != nil; a = a.Parent {
		a.Size -= n.Size
		a.Disk -= n.Disk
		a.Items -= n.Items
	}
	n.Parent = nil
}

// Path returns the full path to this node by walking up to the root.
func (n *Node) Path() string {
	if n.Parent == nil {
		return n.Name
	}
	return filepath.Join(n.Parent.Path(), n.Name)
}

// Ancestors returns the chain from the root down to n (inclusive), useful for
// breadcrumbs.
func (n *Node) Ancestors() []*Node {
	var chain []*Node
	for cur := n; cur != nil; cur = cur.Parent {
		chain = append(chain, cur)
	}
	// reverse into root-first order
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain
}
