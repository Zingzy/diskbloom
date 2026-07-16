// Command diskbloom is a fast, pastel disk-space visualizer for the terminal —
// a WizTree-style treemap that renders right in your shell.
//
// Usage:
//
//	diskbloom [path]
//
// With no argument it scans the current directory.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Zingzy/diskbloom/internal/ui"

	tea "charm.land/bubbletea/v2"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Println("diskbloom", version)
			return
		}
		root = os.Args[1]
	}
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}

	// Alt-screen and mouse are requested per-frame on the View (bubbletea v2).
	if _, err := tea.NewProgram(ui.New(root)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "diskbloom:", err)
		os.Exit(1)
	}
}
