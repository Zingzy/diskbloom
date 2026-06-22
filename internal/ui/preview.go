package ui

import (
	"io"
	"os/exec"
	"runtime"

	tea "charm.land/bubbletea/v2"
)

// launch runs an external command in the background (its own goroutine) with its
// output discarded so it can't corrupt the TUI. It returns when the command
// exits; the launched window/app is independent of the terminal.
func launch(args []string) tea.Cmd {
	if args == nil {
		return nil
	}
	return func() tea.Msg {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
		_ = cmd.Run()
		return nil
	}
}

// previewCmd peeks at a path with the native quick-preview (macOS Quick Look),
// the same thing Finder shows on space.
func previewCmd(path string) tea.Cmd { return launch(previewArgs(path)) }

// openCmd opens a path in its default application (or the file manager).
func openCmd(path string) tea.Cmd { return launch(openArgs(path)) }

func previewArgs(path string) []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"qlmanage", "-p", path} // Quick Look
	case "linux":
		return []string{"xdg-open", path}
	case "windows":
		return []string{"cmd", "/c", "start", "", path}
	default:
		return nil
	}
}

func openArgs(path string) []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"open", path}
	case "linux":
		return []string{"xdg-open", path}
	case "windows":
		return []string{"cmd", "/c", "start", "", path}
	default:
		return nil
	}
}
