package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	activeStyle = lipgloss.NewStyle().Bold(true)
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

// View draws the screen.
func (m Model) View() tea.View {
	v := tea.NewView(m.screen())
	v.AltScreen = true
	return v
}

// screen is the text of the screen.
func (m Model) screen() string {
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
	b.WriteString("\n" + m.statusLine() + "\n")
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
		text := fmt.Sprintf("%s  %s  %s", p.Name, p.Path, rcText(p.RemoteControl))
		if p.Name == m.opening {
			text += "  " + neko.render(m.step(0))
		}
		lines = append(lines, row(m.focus == focusProjects && i == m.projectCursor, text))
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
			fmt.Sprintf("%s %s  %s  %s  %s", m.face(s), s.Name, s.Status, rcText(s.RemoteControl), s.Repo)))
	}
	lines = append(lines, m.ghostRows()...)
	return boxStyle.Render(strings.Join(lines, "\n"))
}

// step is the frame index for a character. With motion off it stays at the
// first frame, so every face is static.
func (m Model) step(n int) int {
	if !m.motion {
		return 0
	}
	return m.frame + n
}

// face draws the character of a session in a column of fixed width.
func (m Model) face(s Session) string {
	if w, ok := m.waves[s.Name]; ok {
		return padFace(waveFace(w), byeWave.frames[0])
	}
	c, n := sessionCharacter(s.Status), m.step(0)
	if s.Status == "running" {
		n = 0
		if m.blink {
			n = 1
		}
	}
	return padFace(c.render(n), c.frames[0])
}

// waveFace draws the bye wave for the ticks that remain. The last tick fades.
func waveFace(w wave) string {
	n := waveTicks - w.left
	if w.left == 1 {
		return faded.Render(byeWave.frame(n))
	}
	return byeWave.render(n)
}

// padFace pads a drawn face to the width of the face column.
func padFace(drawn, plain string) string {
	return drawn + strings.Repeat(" ", max(0, columnWidth()-lipgloss.Width(plain)))
}

// ghostRows draws a row for each closed session that has left the list but
// still waves.
func (m Model) ghostRows() []string {
	var names []string
	for name := range m.waves {
		if !m.listed(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	rows := make([]string, len(names))
	for i, name := range names {
		w := m.waves[name]
		rows[i] = "  " + waveFace(w) + " " + dimStyle.Render(name+"  closed")
	}
	return rows
}

func (m Model) listed(name string) bool {
	for _, s := range m.sessions {
		if s.Name == name {
			return true
		}
	}
	return false
}

// statusLine shows the status text. Hamu leads it while a snapshot or restore
// runs. Piyo leads it while an update runs and after it ends.
func (m Model) statusLine() string {
	text := statusStyle.Render(m.status)
	switch {
	case m.updating:
		return piyoEgg.render(m.step(0)) + " " + text
	case m.hatch > 0:
		return piyoChick.render(m.step(0)) + " " + text
	}
	switch m.storing {
	case 1:
		return hamuStore.render(m.step(0)) + " " + text
	case 2:
		return hamuFree.render(m.step(0)) + " " + text
	}
	return text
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
