//go:build unix

package scan

import (
	"io/fs"
	"syscall"
)

// fileMeta holds the platform-specific facts we need beyond the portable
// fs.FileInfo: the on-disk allocation and inode identity for hard-link dedup.
type fileMeta struct {
	disk  int64 // allocated size in bytes (block count * 512)
	dev   uint64
	ino   uint64
	nlink uint64
}

// statMeta extracts on-disk size and inode identity from a stat result. The
// field casts paper over per-OS type differences (e.g. Nlink is uint16 on
// Darwin but uint64 on Linux).
func statMeta(info fs.FileInfo) fileMeta {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fileMeta{disk: info.Size()}
	}
	return fileMeta{
		disk:  int64(st.Blocks) * 512, // S_BLKSIZE is always 512 here
		dev:   uint64(st.Dev),
		ino:   uint64(st.Ino),
		nlink: uint64(st.Nlink),
	}
}
