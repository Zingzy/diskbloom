package theme

import "testing"

// TestPaletteDistinct verifies the most common types get visibly different
// colors (the point of rank-based assignment) and prints them for eyeballing.
func TestPaletteDistinct(t *testing.T) {
	seen := map[string]int{}
	for i := 0; i < 12; i++ {
		c := PaletteColor(i)
		t.Logf("rank %2d -> %s", i, c)
		if prev, ok := seen[c]; ok {
			t.Errorf("color collision: rank %d and %d both = %s", prev, i, c)
		}
		seen[c] = i
	}
}

func TestPaletteStable(t *testing.T) {
	if PaletteColor(3) != PaletteColor(3) {
		t.Error("PaletteColor should be stable for the same rank")
	}
}
