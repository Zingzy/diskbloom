package render

import (
	"fmt"
	"strconv"
)

// parseHex parses "#RRGGBB" (or "RRGGBB") into 0-255 components. Unparseable
// input yields a mid gray so rendering never panics.
func parseHex(s string) (r, g, b int) {
	if len(s) > 0 && s[0] == '#' {
		s = s[1:]
	}
	if len(s) != 6 {
		return 128, 128, 128
	}
	v, err := strconv.ParseInt(s, 16, 32)
	if err != nil {
		return 128, 128, 128
	}
	return int(v>>16) & 0xff, int(v>>8) & 0xff, int(v) & 0xff
}

func toHex(r, g, b int) string {
	clamp := func(x int) int {
		if x < 0 {
			return 0
		}
		if x > 255 {
			return 255
		}
		return x
	}
	return fmt.Sprintf("#%02X%02X%02X", clamp(r), clamp(g), clamp(b))
}

// blend interpolates between two hex colors; t=0 returns a, t=1 returns b.
func blend(a, b string, t float64) string {
	t = clamp01(t)
	ar, ag, ab := parseHex(a)
	br, bg, bb := parseHex(b)
	mix := func(x, y int) int { return x + int(float64(y-x)*t) }
	return toHex(mix(ar, br), mix(ag, bg), mix(ab, bb))
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}
