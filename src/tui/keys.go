package tui

import "charm.land/bubbles/v2/key"

// keyMap holds every binding. The footer shows the bindings of the focused
// pane, and the help view shows all of them.
type keyMap struct {
	Move     key.Binding
	Tab      key.Binding
	Open     key.Binding
	Enter    key.Binding
	Focus    key.Binding
	Resume   key.Binding
	Add      key.Binding
	Remove   key.Binding
	Rename   key.Binding
	Remote   key.Binding
	Filter   key.Binding
	Close    key.Binding
	Forget   key.Binding
	Snapshot key.Binding
	Restore  key.Binding
	Update   key.Binding
	Help     key.Binding
	Back     key.Binding
	Pick     key.Binding
	Quit     key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Move:     key.NewBinding(key.WithKeys("up", "down", "k", "j"), key.WithHelp("up/down", "move")),
		Tab:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "pane")),
		Open:     key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open")),
		Enter:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		Focus:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "focus")),
		Resume:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "resume")),
		Add:      key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
		Remove:   key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "remove")),
		Rename:   key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "rename")),
		Remote:   key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "remote")),
		Filter:   key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		Close:    key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "close")),
		Forget:   key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "clear")),
		Snapshot: key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "snapshot")),
		Restore:  key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "restore")),
		Update:   key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "update")),
		Help:     key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Back:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Pick:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "resume")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}

// projectKeys is the footer of the project pane. The last two stay when the
// footer must drop keys to fit.
func (k keyMap) projectKeys() []key.Binding {
	return []key.Binding{k.Move, k.Tab, k.Open, k.Resume, k.Add, k.Filter, k.Rename, k.Remove, k.Remote, k.Help, k.Quit}
}

// sessionKeys is the footer of the session pane.
func (k keyMap) sessionKeys() []key.Binding {
	return []key.Binding{k.Move, k.Tab, k.Focus, k.Close, k.Forget, k.Help, k.Quit}
}

// pastKeys is the footer of the past-session list.
func (k keyMap) pastKeys() []key.Binding {
	return []key.Binding{k.Move, k.Pick, k.Back, k.Quit}
}

// ShortHelp lists the bindings of the project pane on one footer line.
func (k keyMap) ShortHelp() []key.Binding { return k.projectKeys() }

// FullHelp lists every binding in groups for the help view.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Move, k.Tab, k.Enter, k.Focus, k.Open, k.Resume, k.Pick},
		{k.Add, k.Remove, k.Rename, k.Remote, k.Filter},
		{k.Close, k.Forget, k.Snapshot, k.Restore, k.Update},
		{k.Help, k.Back, k.Quit},
	}
}
