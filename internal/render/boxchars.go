package render

// Box-drawing with direction bitmasks. Each line cell records which of the four
// edges it connects to; merging two cells is a bitwise OR, so adjacent tile
// borders fuse into correct junctions (├ ┬ ┼ …) instead of doubling up. Corners
// are rounded to match the app's aesthetic.

const (
	dirUp = 1 << iota
	dirDown
	dirLeft
	dirRight
)

var maskToRune = map[int]rune{
	dirUp | dirDown:                      '│',
	dirLeft | dirRight:                   '─',
	dirDown | dirRight:                   '╭',
	dirDown | dirLeft:                    '╮',
	dirUp | dirRight:                     '╰',
	dirUp | dirLeft:                      '╯',
	dirUp | dirDown | dirRight:           '├',
	dirUp | dirDown | dirLeft:            '┤',
	dirDown | dirLeft | dirRight:         '┬',
	dirUp | dirLeft | dirRight:           '┴',
	dirUp | dirDown | dirLeft | dirRight: '┼',
	dirUp:                                '╵',
	dirDown:                              '╷',
	dirLeft:                              '╴',
	dirRight:                             '╶',
}

var runeToMask = invertRuneMap(maskToRune)

// Heavy variant, used for top-level region frames so the blocks you navigate
// stand out from the thin nesting inside them. Corners are sharp (Unicode has no
// rounded heavy corners).
var heavyMaskToRune = map[int]rune{
	dirUp | dirDown:                      '┃',
	dirLeft | dirRight:                   '━',
	dirDown | dirRight:                   '┏',
	dirDown | dirLeft:                    '┓',
	dirUp | dirRight:                     '┗',
	dirUp | dirLeft:                      '┛',
	dirUp | dirDown | dirRight:           '┣',
	dirUp | dirDown | dirLeft:            '┫',
	dirDown | dirLeft | dirRight:         '┳',
	dirUp | dirLeft | dirRight:           '┻',
	dirUp | dirDown | dirLeft | dirRight: '╋',
	dirUp:                                '╹',
	dirDown:                              '╻',
	dirLeft:                              '╸',
	dirRight:                             '╺',
}

var heavyRuneToMask = invertRuneMap(heavyMaskToRune)

func invertRuneMap(m map[int]rune) map[rune]int {
	out := make(map[rune]int, len(m))
	for mask, r := range m {
		out[r] = mask
	}
	return out
}
