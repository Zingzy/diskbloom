package ui

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"diskbloom/internal/render"
	"diskbloom/internal/theme"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
)

// View renders the whole screen: a two-line title, the treemap (or a status
// screen), and a one-line status bar — summing exactly to the terminal height.
// Alt-screen and mouse are requested on the View (v2 sets these per-frame).
func (m Model) View() tea.View {
	content := "diskbloom needs a larger window"
	if m.width >= 24 && m.height >= 6 {
		content = strings.Join([]string{
			m.viewTitle(),
			m.viewContent(),
			m.viewStatus(),
		}, "\n")
		// A modal dims the WHOLE frame (title + content + status) and floats
		// over it, so nothing behind it stays at full brightness.
		if m.confirm != nil {
			content = overlayCenter(content, m.confirmDialog(), m.width, m.height)
		}
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) viewTitle() string {
	name := m.theme.Title.Render("✿ diskbloom")

	var right string
	switch {
	case m.tree != nil:
		right = m.theme.StatusHi.Render(render.HumanSize(m.tree.Disk)) +
			m.theme.Status.Render("  ·  "+formatCount(m.tree.Items)+" files")
	case m.state == stateScanning:
		right = m.theme.Status.Render("scanning…")
	}
	return lineLR(name, right, m.width) + "\n" + m.viewBreadcrumb()
}

func (m Model) viewBreadcrumb() string {
	var names []string
	if m.current != nil {
		for i, n := range m.current.Ancestors() {
			if i == 0 {
				names = append(names, shortenPath(n.Name))
			} else {
				names = append(names, n.Name)
			}
		}
	} else {
		names = []string{shortenPath(m.root)}
	}
	return m.theme.Path.Render(clampLeft(strings.Join(names, " ▸ "), m.width))
}

func (m Model) viewContent() string {
	switch m.state {
	case stateScanning:
		return m.viewScanning()
	case stateError:
		msg := "scan failed"
		if m.err != nil {
			msg = m.err.Error()
		}
		return m.centeredBox(m.theme.Err.Render("✦ " + msg))
	default:
		return m.viewTreemap()
	}
}

func (m Model) viewScanning() string {
	p := m.progress
	head := m.spinner.View() + " " + m.theme.StatusHi.Render("Scanning your disk…")
	stats := m.theme.Status.Render(fmt.Sprintf("%s files · %s dirs · %s",
		formatCount(p.Files), formatCount(p.Dirs), render.HumanSize(p.Bytes)))
	cur := m.theme.Desc.Render(clampLeft(shortenPath(p.Current), maxColumns(m)))
	body := lipgloss.JoinVertical(lipgloss.Center, head, "", stats, cur)
	return m.centeredBox(body)
}

func (m Model) viewTreemap() string { return m.treemapCanvas().Render() }

// treemapCanvas composes the tree pane and the treemap into one shared canvas so
// their borders fuse into a single continuous frame with a clean divider.
func (m Model) treemapCanvas() *render.Canvas {
	treeW, originX, mapW, h := m.paneLayout()
	w, _ := m.contentSize()

	c := render.NewCanvas(w, h)
	if treeW > 0 {
		render.DrawTreePane(c, 0, treeW, h, m.current, m.focusedNode(), m.expanded,
			!m.treeFocused(), m.treeFocused(), m.legend, m.baseColor, m.theme)
	}
	switch {
	case m.current == nil || len(m.current.Children) == 0:
		render.DrawMessage(c, originX, mapW, h, "✦ empty folder", m.theme.BorderHex, m.theme.MutedHex)
	case len(m.tiles) == 0:
		render.DrawMessage(c, originX, mapW, h,
			fmt.Sprintf("✦ %d items too small to display", m.hidden), m.theme.BorderHex, m.theme.MutedHex)
	default:
		render.DrawTreemap(c, m.tiles, m.mapSelIndex(), m.theme, originX, m.fillMode, m.baseColor, m.selColor())
	}
	return c
}

func (m Model) viewStatus() string {
	if m.state != stateReady {
		return ""
	}
	left := m.statusHints()
	if m.flash != "" {
		left = m.theme.StatusHi.Render(m.flash)
	}
	return lineLR(left, m.statusSelected(), m.width)
}

// confirmDialog builds the bordered dialog card: type "delete" to confirm, then
// enter to Trash (recoverable) or shift+enter to delete permanently.
func (m Model) confirmDialog() string {
	cs, n := m.confirm, m.confirm.node
	name := n.Name
	if n.IsDir {
		name += "/"
	}

	style := func(hex string) lipgloss.Style { return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)) }
	dim, white := style(theme.Dim), style(theme.Fg)
	accent := style(m.theme.AccentHex).Bold(true)
	danger := style(theme.Danger).Bold(true)
	keyc := style(theme.Purple).Bold(true)

	var lines []string
	if cs.busy {
		lines = []string{accent.Render("Deleting…"), "", white.Render(name)}
	} else {
		trashKey := "enter"
		if !cs.needsType() {
			trashKey = "y" // small items don't need the phrase to trash
		}
		footer := keyc.Render(trashKey) + dim.Render(" trash · ") +
			danger.Render("shift+enter") + dim.Render(" delete forever · ") +
			keyc.Render("esc") + dim.Render(" cancel")

		lines = []string{
			accent.Render("Delete " + n.Name + "?"), "",
			dim.Render("→ ") + white.Render(truncate(name, 48)),
			dim.Render(render.HumanSize(n.Disk) + " · " + formatCount(n.Items) + " items"), "",
			dim.Render("type ") + accent.Render("delete") + dim.Render(" to confirm"),
			dim.Render("> ") + white.Render(cs.typed) + accent.Render("▏"), "",
			footer,
		}
	}

	body := strings.Join(lines, "\n")
	w, _ := m.contentSize()
	boxW := min(min(64, max(44, lipgloss.Width(body)+6)), max(20, w-4))
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(m.theme.AccentHex)).
		Padding(0, 2).
		Width(boxW).
		Render(body)
}

func (m Model) statusHints() string {
	k, d := m.theme.Key.Render, m.theme.Desc.Render
	hint := func(key, desc string) string { return k(key) + d(" "+desc) }
	if m.showHelp {
		return strings.Join([]string{
			hint("hjkl/←↑↓→", "move"), hint("enter", "open"), hint("space", "preview"),
			hint("⌃x", "delete"), hint("esc", "up"), hint("tab", "focus"),
			hint("t", "tree"), hint("f", "fill:"+m.fillMode.Label()), hint("m", "map"),
			hint("r", "rescan"), hint("?", "less"), hint("q", "quit"),
		}, d("  ·  "))
	}
	if m.treeFocused() {
		return strings.Join([]string{
			hint("↑↓", "move"), hint("→", "expand"), hint("←", "collapse"),
			hint("enter", "open"), hint("tab", "map"), hint("q", "quit"),
		}, d(" · "))
	}
	return strings.Join([]string{
		hint("←↑↓→", "move"), hint("enter", "open"), hint("tab", "tree"),
		hint("?", "help"), hint("q", "quit"),
	}, d(" · "))
}

func (m Model) statusSelected() string {
	hidden := ""
	if m.hidden > 0 {
		hidden = m.theme.Status.Render(fmt.Sprintf("  ·  +%d hidden", m.hidden))
	}
	n := m.selectedNode()
	if n == nil {
		return strings.TrimSpace(hidden)
	}
	name := n.Name
	if n.IsDir {
		name += "/"
	}
	return m.theme.StatusHi.Render(name) +
		m.theme.Status.Render("  "+render.HumanSize(n.Disk)) + hidden
}

// centeredBox renders content centered inside a rounded frame filling the whole
// content area.
func (m Model) centeredBox(content string) string {
	w, h := m.contentSize()
	return m.boxSized(w, h, content)
}

// boxSized renders content centered inside a rounded frame of exactly w×h.
func (m Model) boxSized(w, h int, content string) string {
	if w < 2 || h < 2 {
		return strings.Repeat("\n", max(h-1, 0))
	}
	return lipgloss.NewStyle().
		Width(w - 2).
		Height(h - 2).
		Align(lipgloss.Center, lipgloss.Center).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(m.theme.BorderHex)).
		Render(content)
}

// maxColumns is the usable text width inside the centered box.
func maxColumns(m Model) int {
	w, _ := m.contentSize()
	return max(w-6, 4)
}

// lineLR places left and right on one line of the given width, dropping the
// right segment if there isn't room.
func lineLR(left, right string, width int) string {
	lw, rw := lipgloss.Width(left), lipgloss.Width(right)
	if lw+rw+1 > width {
		right, rw = "", 0
	}
	gap := width - lw - rw
	if gap < 0 {
		gap = 0
	}
	return left + strings.Repeat(" ", gap) + right
}

// clampLeft trims a plain string from the left to fit width, prefixing an
// ellipsis (keeps the most specific tail of a path visible).
func clampLeft(s string, width int) string {
	if runewidth.StringWidth(s) <= width {
		return s
	}
	rs := []rune(s)
	w, i := 0, len(rs)
	for i > 0 && w < width-1 {
		i--
		w += runewidth.RuneWidth(rs[i])
	}
	return "…" + string(rs[i:])
}

// truncate shortens s to maxW display columns, keeping the head and appending
// an ellipsis (good for URLs/paths in the dialog).
func truncate(s string, maxW int) string {
	if runewidth.StringWidth(s) <= maxW {
		return s
	}
	if maxW <= 1 {
		return "…"
	}
	w := 0
	out := make([]rune, 0, maxW)
	for _, r := range s {
		rw := runewidth.RuneWidth(r)
		if w+rw > maxW-1 {
			break
		}
		out = append(out, r)
		w += rw
	}
	return string(out) + "…"
}

func shortenPath(p string) string {
	if p == "" {
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if p == home {
			return "~"
		}
		if strings.HasPrefix(p, home+string(os.PathSeparator)) {
			return "~" + p[len(home):]
		}
	}
	return p
}

// formatCount renders an integer with thousands separators.
func formatCount(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var out strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(c)
	}
	if neg {
		return "-" + out.String()
	}
	return out.String()
}
