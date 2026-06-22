package ui

import "charm.land/bubbles/v2/key"

// keyMap holds every binding the app responds to. Navigation follows the
// diskonaut convention: arrows or hjkl move spatially, Enter descends, Esc/
// Backspace ascends.
type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Left    key.Binding
	Right   key.Binding
	Enter   key.Binding
	Back    key.Binding
	Preview key.Binding
	Delete  key.Binding
	Rescan  key.Binding
	Tree    key.Binding
	Focus   key.Binding
	Fill    key.Binding
	Legend  key.Binding
	Help    key.Binding
	Quit    key.Binding
}

func defaultKeys() keyMap {
	return keyMap{
		Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Left:    key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "left")),
		Right:   key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "right")),
		Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		Back:    key.NewBinding(key.WithKeys("backspace", "esc"), key.WithHelp("esc", "up a level")),
		Preview: key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "preview")),
		Delete:  key.NewBinding(key.WithKeys("ctrl+x"), key.WithHelp("⌃x", "delete")),
		Rescan:  key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "rescan")),
		Tree:    key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "tree pane")),
		Focus:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "focus tree/map")),
		Fill:    key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "fill style")),
		Legend:  key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "color map")),
		Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}
