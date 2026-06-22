package render

import (
	"fmt"

	"github.com/mattn/go-runewidth"
)

// HumanSize formats a byte count with binary (1024-based) units, matching how
// disk tools report "allocated" sizes.
func HumanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	val := float64(n) / float64(div)
	units := []string{"KB", "MB", "GB", "TB", "PB"}
	if val >= 100 {
		return fmt.Sprintf("%.0f %s", val, units[exp])
	}
	return fmt.Sprintf("%.1f %s", val, units[exp])
}

// truncateMiddle shortens s to at most maxW display columns, keeping the head
// and tail and inserting an ellipsis (good for long filenames with telling
// extensions).
func truncateMiddle(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= maxW {
		return s
	}
	if maxW == 1 {
		return "…"
	}
	rs := []rune(s)
	head := (maxW - 1) / 2
	tail := maxW - 1 - head
	return string(rs[:head]) + "…" + string(rs[len(rs)-tail:])
}

// centerPad returns the left offset to center content of width w within maxW.
func centerPad(w, maxW int) int {
	if w >= maxW {
		return 0
	}
	return (maxW - w) / 2
}
