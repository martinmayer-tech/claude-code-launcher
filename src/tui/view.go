package tui

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/key"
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
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// screen is the text of the screen.
func (m Model) screen() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("ccl") + "\n\n")
	switch {
	case m.focus == focusPast:
		b.WriteString(m.pastView())
	case m.showHelp:
		b.WriteString(m.helpView())
	default:
		b.WriteString(m.panes())
	}
	b.WriteString("\n" + m.bottomLine() + "\n")
	b.WriteString(m.footerText() + "\n")
	return b.String()
}

func row(selected bool, text string) string {
	if selected {
		return activeStyle.Render("> " + text)
	}
	return "  " + text
}

// step is the frame index for a character. With motion off it stays at the
// first frame, so every face is static.
func (m Model) step(n int) int {
	if !m.motion {
		return 0
	}
	return m.frame + n
}

// look returns the colour and the pose of a session row. A transition plays
// first. A resting running session shows its first pose between bursts.
func (m Model) look(s Session) (lipgloss.Style, pose) {
	if tr, ok := m.trans[s.Name]; ok {
		return tr.style(), tr.pose()
	}
	c := sessionCharacter(s.Status)
	switch {
	case !m.motion || s.Status == "exited":
		return c.style, c.poses[0]
	case s.Status == "running":
		if m.burst == 0 {
			return c.style, c.poses[0]
		}
		return c.style, c.burstAt(burstTicks-m.burst, seedOf(s.Name), m.beat)
	}
	return c.style, c.at(m.frame, seedOf(s.Name))
}

// face draws the character of a session in a column of fixed width.
func (m Model) face(s Session) string {
	if w, ok := m.waves[s.Name]; ok {
		return padFace(waveFace(w), byeWave.poses[0].face)
	}
	style, p := m.look(s)
	return padFace(style.Render(p.face), p.face)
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

// bottomLine is the open prompt, or the status line when no prompt is open.
func (m Model) bottomLine() string {
	if m.prompt == promptNone {
		return m.statusLine()
	}
	return titleStyle.Render(m.promptLabel()+": ") + m.input.view()
}

// footerBindings are the keys of the focused pane.
func (m Model) footerBindings() []key.Binding {
	switch m.focus {
	case focusPast:
		return m.keys.pastKeys()
	case focusSessions:
		return m.keys.sessionKeys()
	case focusProjects:
	}
	return m.keys.projectKeys()
}

// footerText draws the keys of the focused pane on one line. When the line
// would pass the window width, it drops keys from the end of the list, and it
// keeps the last two, help and quit.
func (m Model) footerText() string {
	keys := m.footerBindings()
	width := m.totalWidth()
	size := func(bs []key.Binding) int {
		n := 0
		for _, b := range bs {
			n += lipgloss.Width(b.Help().Key+" "+b.Help().Desc) + 2
		}
		return n
	}
	for len(keys) > 2 && size(keys) > width {
		keys = append(keys[:len(keys)-3], keys[len(keys)-2:]...)
	}
	return m.help.ShortHelpView(keys)
}

// helpView lists every key in a box.
func (m Model) helpView() string {
	var lines []string
	lines = append(lines, heading("Keys (? or esc closes)", true))
	for _, group := range m.keys.FullHelp() {
		for _, b := range group {
			lines = append(lines, fmt.Sprintf("  %-9s %s", b.Help().Key, b.Help().Desc))
		}
		lines = append(lines, "")
	}
	return boxStyle.Render(strings.Join(lines[:len(lines)-1], "\n"))
}
