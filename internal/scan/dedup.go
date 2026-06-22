package scan

import "sync"

// dedupShards is the number of independently-locked maps in the deduper. A
// power of two so we can mask instead of modulo. Sharding keeps lock
// contention low during the parallel scan.
const dedupShards = 128

// inode uniquely identifies a file's storage across mounted volumes.
type inode struct{ dev, ino uint64 }

// deduper records which inodes have already had their bytes counted, so that
// hard links pointing at the same data are not double-counted.
type deduper struct {
	shards [dedupShards]struct {
		mu   sync.Mutex
		seen map[inode]struct{}
	}
}

func newDeduper() *deduper {
	d := &deduper{}
	for i := range d.shards {
		d.shards[i].seen = make(map[inode]struct{})
	}
	return d
}

// mark records (dev, ino) and reports whether it had already been seen.
// The first observation returns false (count it); later ones return true.
func (d *deduper) mark(dev, ino uint64) bool {
	sh := &d.shards[ino&(dedupShards-1)]
	key := inode{dev, ino}
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if _, ok := sh.seen[key]; ok {
		return true
	}
	sh.seen[key] = struct{}{}
	return false
}
