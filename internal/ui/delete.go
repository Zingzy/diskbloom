package ui

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/Zingzy/diskbloom/internal/scan"

	tea "charm.land/bubbletea/v2"
)

// Thresholds above which even a Trash delete demands a typed confirmation.
const (
	bigDeleteBytes = 1 << 30 // 1 GiB
	bigDeleteItems = 1000
)

// confirmState backs the delete confirmation modal. A nil *confirmState means no
// modal is open. The action is chosen at confirm time: enter trashes,
// shift+enter deletes permanently.
type confirmState struct {
	node  *scan.Node
	typed string // accumulated type-to-confirm text
	busy  bool   // deletion in progress
}

// needsType reports whether trashing this item requires typing the phrase first
// (large items). Permanent deletes always require it, enforced at confirm time.
func (cs *confirmState) needsType() bool {
	return cs.node.Disk > bigDeleteBytes || cs.node.Items > bigDeleteItems
}

// confirmed reports whether the user has typed the confirmation phrase. We use a
// short fixed word so long file names don't have to be retyped.
func (cs *confirmState) confirmed() bool {
	return strings.TrimSpace(strings.ToLower(cs.typed)) == "delete"
}

// deleteDoneMsg reports the outcome of a delete.
type deleteDoneMsg struct {
	node      *scan.Node
	permanent bool
	err       error
}

// deleteCmd performs the delete in the background and reports the result. Trash
// is recoverable; permanent uses os.RemoveAll.
func deleteCmd(n *scan.Node, permanent bool) tea.Cmd {
	path := n.Path()
	return func() tea.Msg {
		var err error
		if permanent {
			err = os.RemoveAll(path)
		} else {
			err = moveToTrash(path)
		}
		return deleteDoneMsg{node: n, permanent: permanent, err: err}
	}
}

// moveToTrash moves path to the platform Trash/Recycle Bin (recoverable).
func moveToTrash(path string) error {
	switch runtime.GOOS {
	case "darwin":
		// Pass the path as an argv item so no AppleScript escaping is needed.
		return run(exec.Command("osascript",
			"-e", "on run argv",
			"-e", `tell application "Finder" to delete (POSIX file (item 1 of argv) as alias)`,
			"-e", "end run", path))
	case "linux":
		if p, err := exec.LookPath("gio"); err == nil {
			return run(exec.Command(p, "trash", path))
		}
		if p, err := exec.LookPath("trash-put"); err == nil {
			return run(exec.Command(p, path))
		}
		return fmt.Errorf("no trash utility found (install gio or trash-cli)")
	default:
		return fmt.Errorf("trash not supported on %s — use permanent delete", runtime.GOOS)
	}
}

// run executes cmd, discarding stdout but surfacing stderr in any error.
func run(cmd *exec.Cmd) error {
	var stderr bytes.Buffer
	cmd.Stdout = io.Discard
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if s := strings.TrimSpace(stderr.String()); s != "" {
			return fmt.Errorf("%s", s)
		}
		return err
	}
	return nil
}
