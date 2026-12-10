package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"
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

// branchTag returns the text that follows a project name, and its width. It
// takes at most room columns. It is empty for a folder with no branch, or when
// fewer than 2 columns remain for the branch.
func (m Model) branchTag(path string, room int) (string, int) {
	s := m.git[path]
	mark := ""
	if s.Dirty {
		mark = " *"
	}
	room -= 1 + len(mark)
	if s.Branch == "" || room < 2 {
		return "", 0
	}
	branch := fit(s.Branch, room)
	tag := " " + m.theme.dim.Render(branch)
	if mark != "" {
		tag += m.theme.dim.Render(mark)
	}
	return tag, 1 + runewidth.StringWidth(branch) + len(mark)
}
