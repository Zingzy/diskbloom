//go:build !unix

package scan

import "io/fs"

// fileMeta mirrors the unix definition; on platforms without block counts we
// fall back to the logical size and skip hard-link dedup.
type fileMeta struct {
	disk  int64
	dev   uint64
	ino   uint64
	nlink uint64
}

func statMeta(info fs.FileInfo) fileMeta {
	return fileMeta{disk: info.Size()}
}
