package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	activeStyle = lipgloss.NewStyle().Bold(true)
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

// View draws the screen.
func (m Model) View() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("ccl") + "\n\n")
	if m.focus == focusPast {
		b.WriteString(m.pastView())
	} else {
		b.WriteString(m.projectsView() + "\n" + m.sessionsView())
	}
	b.WriteString("\n" + statusStyle.Render(m.status) + "\n")
	b.WriteString(m.help.View(m.keys) + "\n")
	return b.String()
}

func row(selected bool, text string) string {
	if selected {
		return activeStyle.Render("> " + text)
	}
	return "  " + text
}

func (m Model) projectsView() string {
	lines := []string{heading("Projects", m.focus == focusProjects)}
	switch {
	case !m.loaded:
		lines = append(lines, dimStyle.Render("  loading"))
	case len(m.projects) == 0:
		lines = append(lines, dimStyle.Render("  no projects. Run ccl project add {path} to add one"))
	}
	for i, p := range m.projects {
		lines = append(lines, row(m.focus == focusProjects && i == m.projectCursor,
			fmt.Sprintf("%s  %s  %s", p.Name, p.Path, rcText(p.RemoteControl))))
	}
	return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m Model) sessionsView() string {
	lines := []string{heading("Sessions", m.focus == focusSessions)}
	switch {
	case !m.loaded:
		lines = append(lines, dimStyle.Render("  loading"))
	case len(m.sessions) == 0:
		lines = append(lines, dimStyle.Render("  no sessions"))
	}
	for i, s := range m.sessions {
		lines = append(lines, row(m.focus == focusSessions && i == m.sessionCursor,
			fmt.Sprintf("%s  %s  %s  %s", s.Name, s.Status, rcText(s.RemoteControl), s.Repo)))
	}
	return boxStyle.Render(strings.Join(lines, "\n"))
}

func (m Model) pastView() string {
	lines := []string{heading("Past sessions of "+m.pastProject+" (enter resumes, esc returns)", true)}
	if len(m.past) == 0 {
		lines = append(lines, dimStyle.Render("  no past sessions"))
	}
	for i, p := range m.past {
		title := p.Title
		if title == "" {
			title = "(no title)"
		}
		lines = append(lines, row(i == m.pastCursor,
			fmt.Sprintf("%s  %s  %s", p.ID, p.LastActive.Local().Format("2006-01-02 15:04"), title)))
	}
	return boxStyle.Render(strings.Join(lines, "\n"))
}

func heading(text string, active bool) string {
	if active {
		return titleStyle.Render(text)
	}
	return dimStyle.Render(text)
}

func rcText(on bool) string {
	if on {
		return "remote-control on"
	}
	return "remote-control off"
}
