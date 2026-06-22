// Package scan walks a filesystem subtree and builds a size-aggregated Node
// tree. It is the performance-critical core: directories are read with
// os.ReadDir and traversed concurrently, files are stat-ed for their on-disk
// allocation, and hard links are de-duplicated so bytes are counted once.
//
// The Scanner interface lets a faster platform-specific implementation (e.g. a
// macOS getattrlistbulk path) drop in later without touching callers.
package scan

import "context"

// Options configures a scan.
type Options struct {
	Root        string // directory (or file) to scan
	Concurrency int    // max concurrent directory readers; <=0 picks a default
}

// Progress is a live snapshot of an in-flight scan.
type Progress struct {
	Files   int64  // files counted
	Dirs    int64  // directories visited
	Bytes   int64  // on-disk bytes counted
	Current string // directory currently being read
}

// Scanner builds a Node tree for a root and reports live progress.
type Scanner interface {
	// Scan walks the root and returns its aggregated tree. It honors ctx
	// cancellation, returning the partial tree alongside ctx.Err().
	Scan(ctx context.Context) (*Node, error)
	// Progress returns a snapshot safe to call from another goroutine.
	Progress() Progress
}

// New returns the best Scanner for the current platform. Today that is the
// portable concurrent walker everywhere; a macOS fast path can be selected
// here in the future.
func New(opts Options) Scanner {
	return newGeneric(opts)
}
