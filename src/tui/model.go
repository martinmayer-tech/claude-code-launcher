package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RefreshInterval is how often the model reloads the session list.
const RefreshInterval = 2 * time.Second

type focus int

const (
	focusProjects focus = iota
	focusSessions
	focusPast
)

// scheduleTick is a variable so tests can swap the timer.
var scheduleTick = func(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return tickMsg{} })
}

type (
	tickMsg   struct{}
	loadedMsg struct {
		projects []Project
		sessions []Session
		err      error
	}
	sessionsMsg struct {
		sessions []Session
		err      error
	}
	pastMsg struct {
		project string
		items   []PastSession
		err     error
	}
	resultMsg struct {
		text string
		err  error
	}
)

// Model is the Bubble Tea model of the TUI. It holds no data of its own beyond
// the last lists that the backend returned.
type Model struct {
	backend Backend
	keys    keyMap
	help    help.Model

	projects []Project
	sessions []Session
	past     []PastSession

	focus         focus
	projectCursor int
	sessionCursor int
	pastCursor    int
	pastProject   string

	// confirmClose holds the session name while a close awaits its second press.
	confirmClose string
	status       string
	width        int
	quitting     bool
	// loaded turns true after the first load ends, so the first frame
	// shows loading and not an empty state.
	loaded bool
}

// New builds the model around a backend.
func New(b Backend) Model {
	return Model{backend: b, keys: newKeyMap(), help: newHelp()}
}

// newHelp builds the footer with fixed colours. The default help styles use
// adaptive colours, which make the renderer query the terminal for its
// background.
func newHelp() help.Model {
	h := help.New()
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	h.Styles = help.Styles{
		Ellipsis:       dim,
		ShortKey:       dim,
		ShortDesc:      dim,
		ShortSeparator: dim,
		FullKey:        dim,
		FullDesc:       dim,
		FullSeparator:  dim,
	}
	return h
}

// Init loads both lists and starts the refresh timer.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadAll(), scheduleTick(RefreshInterval))
}

func (m Model) loadAll() tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		var msg loadedMsg
		msg.projects, msg.err = b.Projects()
		if msg.err != nil {
			return msg
		}
		msg.sessions, msg.err = b.Sessions()
		return msg
	}
}

func (m Model) loadSessions() tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		s, err := b.Sessions()
		return sessionsMsg{sessions: s, err: err}
	}
}

func (m Model) act(f func() (string, error)) tea.Cmd {
	return func() tea.Msg {
		text, err := f()
		return resultMsg{text: text, err: err}
	}
}

// Update handles one message.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.help.Width = msg.Width
	case tickMsg:
		if m.quitting {
			return m, nil
		}
		return m, tea.Batch(m.loadSessions(), scheduleTick(RefreshInterval))
	case loadedMsg:
		m.loaded = true
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		m.projects = msg.projects
		m.setSessions(msg.sessions)
		m.projectCursor = clamp(m.projectCursor, len(m.projects))
	case sessionsMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		m.setSessions(msg.sessions)
	case pastMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
			return m, nil
		}
		m.past, m.pastProject, m.pastCursor, m.focus = msg.items, msg.project, 0, focusPast
		m.status = ""
	case resultMsg:
		if msg.err != nil {
			m.status = "error: " + msg.err.Error()
		} else {
			m.status = msg.text
		}
		return m, m.loadSessions()
	case tea.KeyMsg:
		return m.onKey(msg)
	}
	return m, nil
}

func (m *Model) setSessions(s []Session) {
	m.sessions = s
	m.sessionCursor = clamp(m.sessionCursor, len(s))
}

func clamp(i, n int) int {
	if i >= n {
		i = n - 1
	}
	if i < 0 {
		i = 0
	}
	return i
}

func (m Model) onKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.Quit) {
		m.quitting = true
		return m, tea.Quit
	}
	if m.confirmClose != "" {
		name := m.confirmClose
		m.confirmClose = ""
		if key.Matches(msg, m.keys.Close) {
			b := m.backend
			return m, m.act(func() (string, error) { return b.Close(name) })
		}
		m.status = "close cancelled"
		return m, nil
	}
	if m.focus == focusPast {
		return m.onPastKey(msg)
	}
	switch {
	case key.Matches(msg, m.keys.Move):
		m.move(msg.String())
	case key.Matches(msg, m.keys.Tab):
		if m.focus == focusProjects {
			m.focus = focusSessions
		} else {
			m.focus = focusProjects
		}
	case key.Matches(msg, m.keys.Open):
		return m.onProjectKey(func(b Backend, p Project) (string, error) { return b.Open(p.Name) })
	case key.Matches(msg, m.keys.Resume):
		return m.onResumeKey()
	case key.Matches(msg, m.keys.Close):
		if len(m.sessions) == 0 {
			m.status = "no session to close"
			return m, nil
		}
		name := m.sessions[m.sessionCursor].Name
		m.confirmClose = name
		m.status = fmt.Sprintf("close %s? press c again to confirm, any other key cancels", name)
	case key.Matches(msg, m.keys.Snapshot):
		b := m.backend
		return m, m.act(b.Snapshot)
	case key.Matches(msg, m.keys.Restore):
		b := m.backend
		return m, m.act(b.Restore)
	}
	return m, nil
}

func (m Model) onProjectKey(f func(Backend, Project) (string, error)) (tea.Model, tea.Cmd) {
	if len(m.projects) == 0 {
		m.status = "no project selected. Run ccl project add {path}"
		return m, nil
	}
	b, p := m.backend, m.projects[m.projectCursor]
	return m, m.act(func() (string, error) { return f(b, p) })
}

func (m Model) onResumeKey() (tea.Model, tea.Cmd) {
	if len(m.projects) == 0 {
		m.status = "no project selected. Run ccl project add {path}"
		return m, nil
	}
	b, name := m.backend, m.projects[m.projectCursor].Name
	return m, func() tea.Msg {
		items, err := b.PastSessions(name)
		return pastMsg{project: name, items: items, err: err}
	}
}

func (m Model) onPastKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.focus = focusProjects
	case "up", "k":
		m.pastCursor = clamp(m.pastCursor-1, len(m.past))
	case "down", "j":
		m.pastCursor = clamp(m.pastCursor+1, len(m.past))
	case "enter":
		if len(m.past) == 0 {
			return m, nil
		}
		b, project, id := m.backend, m.pastProject, m.past[m.pastCursor].ID
		m.focus = focusProjects
		m.status = "resuming " + id + ". This waits up to 10 seconds."
		return m, m.act(func() (string, error) { return b.Resume(project, id) })
	}
	return m, nil
}

func (m *Model) move(k string) {
	d := 1
	if k == "up" || k == "k" {
		d = -1
	}
	if m.focus == focusSessions {
		m.sessionCursor = clamp(m.sessionCursor+d, len(m.sessions))
		return
	}
	m.projectCursor = clamp(m.projectCursor+d, len(m.projects))
}
