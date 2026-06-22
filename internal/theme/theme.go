// Package theme defines the pastel palette and Lipgloss styles used across the
// UI. It is the single source of truth for color, so the look can be retuned in
// one place.
package theme

import (
	"math"

	"charm.land/lipgloss/v2"
	"github.com/lucasb-eyer/go-colorful"
)

// Pastel palette. Soft pinks and purples with desaturated accents.
const (
	Pink   = "#F6A6C1"
	Purple = "#B9A7F0"
	Lilac  = "#C9B3F0"
	Mint   = "#A7E8C0"
	Sky    = "#A6D8F0"
	Peach  = "#F6C9A0"
	Yellow = "#F5E0A3"
	Coral  = "#F6A89A"
	Rose   = "#E7B7D4"
	Gray   = "#C2C2CF"
	Slate  = "#9AA0C0"

	Fg     = "#ECE6F7"
	Dim    = "#8A86A8"
	Border = "#6E6A8F"
	Ink    = "#2A2440" // dark text for light fills
	Muted  = "#46425E" // small tiles recede toward this
	Danger = "#F87171" // destructive/permanent actions
)

// Theme bundles the palette and ready-made styles.
type Theme struct {
	BorderHex    string
	AccentHex    string
	AccentDimHex string // accent for the unfocused pane's selection
	SelectHex    string // the selected region's outline/label (bright white)
	MutedHex     string

	Title    lipgloss.Style
	Path     lipgloss.Style
	PathSep  lipgloss.Style
	Status   lipgloss.Style
	StatusHi lipgloss.Style
	Key      lipgloss.Style
	Desc     lipgloss.Style
	Spinner  lipgloss.Style
	Err      lipgloss.Style
}

const (
	goldenAngle = 137.508 // step between successive palette hues

	// FolderNeutral colors folders with no files / extensionless files.
	FolderNeutral = "#8790C4"
	// Unranked colors file types outside the top palette (the long tail).
	Unranked = "#7F7C99"
)

// PaletteColor returns the color for the i-th most common file type in the tree.
// Hues step by the golden angle so the most common types land far apart on the
// wheel — the types you actually see are guaranteed easy to tell apart.
func PaletteColor(i int) string {
	hue := math.Mod(float64(i)*goldenAngle, 360)
	return colorful.Hsl(hue, 0.58, 0.70).Clamped().Hex()
}

// New returns the default pastel theme.
func New() Theme {
	style := func(c string) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(c))
	}
	return Theme{
		BorderHex:    Border,
		AccentHex:    Pink,
		AccentDimHex: "#A37C90",
		SelectHex:    "#FFFFFF",
		MutedHex:     Muted,

		Title:    style(Pink).Bold(true),
		Path:     style(Lilac),
		PathSep:  style(Dim),
		Status:   style(Dim),
		StatusHi: style(Fg).Bold(true),
		Key:      style(Purple).Bold(true),
		Desc:     style(Dim),
		Spinner:  style(Pink),
		Err:      style(Coral).Bold(true),
	}
}
