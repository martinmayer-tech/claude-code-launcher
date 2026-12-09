package tui

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// View draws the screen.
func (m Model) View() tea.View {
	v := tea.NewView(m.screen())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// screen is the text of the screen, with the selection in reverse video.
func (m Model) screen() string { return m.withSelection(m.baseScreen()) }

// baseScreen is the text of the screen with no selection drawn.
func (m Model) baseScreen() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	b.WriteString(m.header() + "\n\n")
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
	if m.theme.plain {
		return stripColour(b.String())
	}
	return b.String()
}

// header is the title line: the name, the version, and the counts.
func (m Model) header() string {
	running := 0
	for _, s := range m.sessions {
		if s.Status == "running" {
			running++
		}
	}
	name := "ccl"
	if m.version != "" {
		name += " " + m.version
	}
	counts := fmt.Sprintf(" · %d projects · %d running", len(m.projects), running)
	return m.theme.title.Render(name) + m.theme.dim.Render(counts)
}

// row draws one list row. The selected row draws as a bar of width w.
func (m Model) row(selected bool, text string, w int) string {
	if selected {
		return m.theme.selected("> "+text, w)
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
func (m Model) look(s Session) (tone, pose) {
	if tr, ok := m.trans[s.Name]; ok {
		return tr.tone(), tr.pose()
	}
	c := sessionCharacter(s.Status)
	switch {
	case !m.motion || s.Status == "exited":
		return c.tone, c.poses[0]
	case s.Status == "running":
		if m.burst == 0 {
			return c.tone, c.poses[0]
		}
		return c.tone, c.burstAt(burstTicks-m.burst, seedOf(s.Name), m.beat)
	}
	return c.tone, c.at(m.frame, seedOf(s.Name))
}

// face draws the character of a session in a column of fixed width.
func (m Model) face(s Session) string {
	if w, ok := m.waves[s.Name]; ok {
		return padFace(m.waveFace(w), byeWave.poses[0].face)
	}
	t, p := m.look(s)
	return padFace(m.theme.tone(t).Render(p.face), p.face)
}

// waveFace draws the bye wave for the ticks that remain. The last tick fades.
func (m Model) waveFace(w wave) string {
	n := waveTicks - w.left
	if w.left == 1 {
		return m.theme.tone(faded).Render(byeWave.frame(n))
	}
	return byeWave.render(m.theme, n)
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
		rows[i] = "  " + m.waveFace(w) + " " + m.theme.dim.Render(name+"  closed")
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
	text := m.theme.status.Render(m.status)
	switch {
	case m.updating:
		return piyoEgg.render(m.theme, m.step(0)) + " " + text
	case m.hatch > 0:
		return piyoChick.render(m.theme, m.step(0)) + " " + text
	}
	switch m.storing {
	case 1:
		return hamuStore.render(m.theme, m.step(0)) + " " + text
	case 2:
		return hamuFree.render(m.theme, m.step(0)) + " " + text
	}
	return text
}

func (m Model) pastView() string {
	lines := []string{m.heading("Past sessions of "+m.pastProject+" (enter resumes, esc returns)", true)}
	if len(m.past) == 0 {
		lines = append(lines, m.theme.dim.Render("  no past sessions"))
	}
	for i, p := range m.past {
		title := p.Title
		if title == "" {
			title = "(no title)"
		}
		lines = append(lines, m.row(i == m.pastCursor,
			fmt.Sprintf("%s  %s  %s", p.ID, p.LastActive.Local().Format("2006-01-02 15:04"), title), 0))
	}
	return m.theme.box(true).Render(strings.Join(lines, "\n"))
}

func (m Model) heading(text string, active bool) string {
	if active {
		return m.theme.title.Render(text)
	}
	return m.theme.dim.Render(text)
}

// bottomLine is the open prompt, or the status line when no prompt is open.
func (m Model) bottomLine() string {
	if m.prompt == promptNone {
		return m.statusLine()
	}
	line := m.theme.title.Render(m.promptLabel()+": ") + m.input.view()
	if m.promptNote != "" {
		return m.theme.status.Render(m.promptNote) + "\n" + line
	}
	return line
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

// footerText draws the keys of the focused pane on one line, then the total
// of waiting sessions. When the line would pass the window width, it drops keys
// from the end of the list, and it keeps the last two, help and quit.
func (m Model) footerText() string {
	keys := m.footerBindings()
	width := m.totalWidth()
	suffix := ""
	if n := m.waitingTotal(); n > 0 {
		text := fmt.Sprintf("%d waiting", n)
		suffix = "  " + m.theme.tone(badgeWarn).Render(text)
		width -= lipgloss.Width(suffix)
	}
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
	return m.help.ShortHelpView(keys) + suffix
}

// helpView lists every key in a box.
func (m Model) helpView() string {
	var lines []string
	lines = append(lines, m.heading("Keys (? or esc closes)", true))
	for _, group := range m.keys.FullHelp() {
		for _, b := range group {
			lines = append(lines, fmt.Sprintf("  %-9s %s", b.Help().Key, b.Help().Desc))
		}
		lines = append(lines, "")
	}
	return m.theme.box(true).Render(strings.Join(lines[:len(lines)-1], "\n"))
}
