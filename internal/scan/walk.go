package scan

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
)

// generic is the portable Scanner: recursive os.ReadDir traversal with bounded
// concurrency. It reaches the same performance tier as gdu/diskus.
type generic struct {
	opts  Options
	sem   chan struct{} // bounds the number of concurrent directory goroutines
	dedup *deduper

	files   atomic.Int64
	dirs    atomic.Int64
	bytes   atomic.Int64
	current atomic.Pointer[string]
}

func newGeneric(opts Options) *generic {
	c := opts.Concurrency
	if c <= 0 {
		c = 2 * runtime.GOMAXPROCS(0)
	}
	return &generic{
		opts:  opts,
		sem:   make(chan struct{}, c),
		dedup: newDeduper(),
	}
}

func (s *generic) Progress() Progress {
	p := Progress{
		Files: s.files.Load(),
		Dirs:  s.dirs.Load(),
		Bytes: s.bytes.Load(),
	}
	if cur := s.current.Load(); cur != nil {
		p.Current = *cur
	}
	return p
}

func (s *generic) Scan(ctx context.Context) (*Node, error) {
	root := filepath.Clean(s.opts.Root)
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return s.fileNode(root, info), nil
	}
	node := s.walk(ctx, root, root)
	return node, ctx.Err()
}

// walk reads the directory at path and recurses into subdirectories, spawning a
// goroutine per subdir when a concurrency token is free and otherwise
// descending inline. This guarantees forward progress (no deadlock) while
// bounding parallelism.
func (s *generic) walk(ctx context.Context, path, name string) *Node {
	node := &Node{Name: name, IsDir: true}
	s.dirs.Add(1)
	p := path
	s.current.Store(&p)

	entries, err := os.ReadDir(path)
	if err != nil {
		node.ReadErr = true
		return node
	}

	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		full := filepath.Join(path, e.Name())

		if e.IsDir() {
			select {
			case s.sem <- struct{}{}:
				wg.Add(1)
				go func(full, nm string) {
					defer wg.Done()
					defer func() { <-s.sem }()
					child := s.walk(ctx, full, nm)
					mu.Lock()
					node.addChild(child)
					mu.Unlock()
				}(full, e.Name())
			default:
				child := s.walk(ctx, full, e.Name())
				mu.Lock()
				node.addChild(child)
				mu.Unlock()
			}
			continue
		}

		info, ierr := e.Info()
		if ierr != nil {
			continue
		}
		child := s.fileNode(e.Name(), info)
		mu.Lock()
		node.addChild(child)
		mu.Unlock()
	}

	wg.Wait()
	node.finalize()
	return node
}

// fileNode builds a leaf node, accounting for hard links so shared data is
// counted only once.
func (s *generic) fileNode(name string, info fs.FileInfo) *Node {
	n := &Node{Name: name, Items: 1, Size: info.Size()}
	m := statMeta(info)
	disk := m.disk
	if m.nlink > 1 && s.dedup.mark(m.dev, m.ino) {
		disk, n.Size, n.Hardlink = 0, 0, true
	}
	n.Disk = disk
	s.files.Add(1)
	s.bytes.Add(disk)
	return n
}
