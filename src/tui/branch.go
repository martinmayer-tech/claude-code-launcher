package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// GitInterval is how often the model reads the git state of the projects.
const GitInterval = 10 * time.Second

// scheduleGit is a variable so tests can swap the timer.
var scheduleGit = func(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return gitTickMsg{} })
}

type (
	gitTickMsg struct{}
	// gitMsg carries one read of the git states, keyed by project folder.
	gitMsg struct{ states map[string]GitState }
)

// readGit reads the git state of every project folder. It returns nil when
// there is no project or the model is quitting.
func (m Model) readGit() tea.Cmd {
	if m.quitting || len(m.projects) == 0 {
		return nil
	}
	b := m.backend
	paths := make([]string, len(m.projects))
	for i, p := range m.projects {
		paths[i] = p.Path
	}
	return func() tea.Msg { return gitMsg{states: b.GitStates(paths)} }
}

// branchTag returns the text that follows a project name. It takes at most room
// columns. It is empty for a folder with no branch, or when fewer than 2
// columns remain for the branch.
func (m Model) branchTag(path string, room int) string {
	s := m.git[path]
	mark := ""
	if s.Dirty {
		mark = " *"
	}
	room -= 1 + len(mark)
	if s.Branch == "" || room < 2 {
		return ""
	}
	return " " + m.theme.dim.Render(cutBranch(s.Branch, room)+mark)
}

// cutBranch cuts s to w columns as lipgloss measures it, because lipgloss draws
// the box.
func cutBranch(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)+"…") > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
