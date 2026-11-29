package tui

import "charm.land/bubbles/v2/key"

// keyMap holds the bindings that the footer shows.
type keyMap struct {
	Move     key.Binding
	Tab      key.Binding
	Open     key.Binding
	Resume   key.Binding
	Close    key.Binding
	Snapshot key.Binding
	Restore  key.Binding
	Update   key.Binding
	Quit     key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Move:     key.NewBinding(key.WithKeys("up", "down", "k", "j"), key.WithHelp("up/down", "move")),
		Tab:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch")),
		Open:     key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open")),
		Resume:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "resume")),
		Close:    key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "close")),
		Snapshot: key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "snapshot")),
		Restore:  key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "restore")),
		Update:   key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "update")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// ShortHelp lists the bindings on one footer line.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Move, k.Tab, k.Open, k.Resume, k.Close, k.Snapshot, k.Restore, k.Update, k.Quit}
}

// FullHelp is the same list as one column.
func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }
