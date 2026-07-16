package ui

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/Zingzy/diskbloom/internal/scan"
	"github.com/Zingzy/diskbloom/internal/theme"
)

// baseColor returns a node's display hue: files by their own extension, folders
// by the extension that dominates their contents (so a folder of videos looks
// like a video). Folder results are memoized — the tree is immutable post-scan.
func (m Model) baseColor(n *scan.Node) string {
	if !n.IsDir {
		return m.extColor(extOf(n.Name))
	}
	if c, ok := m.colorCache[n]; ok {
		return c
	}
	c := m.extColor(dominantExt(n))
	if m.colorCache != nil {
		m.colorCache[n] = c
	}
	return c
}

// extColor maps an extension to its rank-assigned palette color, falling back to
// a neutral for folders-without-files and a long-tail color for rare types.
func (m Model) extColor(ext string) string {
	if ext == "" || ext == "—" {
		return theme.FolderNeutral
	}
	if c, ok := m.extColors[ext]; ok {
		return c
	}
	return theme.Unranked
}

// dominantExt returns the extension accounting for the most bytes-on-disk in the
// subtree rooted at n, or "" if it contains no files.
func dominantExt(n *scan.Node) string {
	sums := map[string]int64{}
	var walk func(x *scan.Node)
	walk = func(x *scan.Node) {
		for _, c := range x.Children {
			if c.IsDir {
				walk(c)
			} else if e := extOf(c.Name); e != "" {
				sums[e] += c.Disk
			}
		}
	}
	walk(n)

	best, bestN := "", int64(0)
	for e, s := range sums {
		if s > bestN {
			best, bestN = e, s
		}
	}
	return best
}

// buildExtColors ranks the tree's file extensions by total size and assigns the
// top ones palette colors (golden-angle stepped), so the most common types are
// the most distinct. The long tail shares the neutral color.
func buildExtColors(root *scan.Node) map[string]string {
	const topN = 20
	sums := map[string]int64{}
	var walk func(n *scan.Node)
	walk = func(n *scan.Node) {
		for _, c := range n.Children {
			if c.IsDir {
				walk(c)
			} else if e := extOf(c.Name); e != "" {
				sums[e] += c.Disk
			}
		}
	}
	if root != nil {
		walk(root)
	}

	exts := make([]string, 0, len(sums))
	for e := range sums {
		exts = append(exts, e)
	}
	sort.Slice(exts, func(i, j int) bool {
		if sums[exts[i]] != sums[exts[j]] {
			return sums[exts[i]] > sums[exts[j]]
		}
		return exts[i] < exts[j]
	})

	colors := make(map[string]string, topN)
	for i, e := range exts {
		if i >= topN {
			break
		}
		colors[e] = theme.PaletteColor(i)
	}
	return colors
}

func extOf(name string) string {
	return strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
}
