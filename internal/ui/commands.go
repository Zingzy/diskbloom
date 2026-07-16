package ui

import (
	"time"

	"github.com/Zingzy/diskbloom/internal/scan"

	tea "charm.land/bubbletea/v2"
)

// progressInterval is how often the scanning screen refreshes its counters.
const progressInterval = 100 * time.Millisecond

// scanDoneMsg is delivered when the background scan finishes.
type scanDoneMsg struct {
	tree *scan.Node
	err  error
}

// tickMsg drives periodic progress updates while scanning.
type tickMsg time.Time

// scanCmd runs the scan in the background. Bubble Tea executes commands in their
// own goroutine, so this blocks only that goroutine and yields a message when
// the scan completes.
func (m Model) scanCmd() tea.Cmd {
	return func() tea.Msg {
		tree, err := m.scanner.Scan(m.ctx)
		return scanDoneMsg{tree: tree, err: err}
	}
}

// tickCmd schedules the next progress refresh.
func tickCmd() tea.Cmd {
	return tea.Tick(progressInterval, func(t time.Time) tea.Msg { return tickMsg(t) })
}
