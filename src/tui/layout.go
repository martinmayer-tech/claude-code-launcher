package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
)

const (
	// sideBySideWidth is the narrowest window that shows the panes side by side.
	sideBySideWidth = 80
	// defaultWidth stands in for the window width before the first size message.
	defaultWidth = 100
	// paneTop is the screen row of the top border of the first pane. The title
	// and one blank line sit above it.
	paneTop = 2
	// boxChrome is the columns that the border and padding of a box take.
	boxChrome = 4
)

// totalWidth is the window width, or the default before the first size message.
func (m Model) totalWidth() int {
	if m.width <= 0 {
		return defaultWidth
	}
	return m.width
}

func (m Model) sideBySide() bool { return m.totalWidth() >= sideBySideWidth }

// paneWidths returns the outer width of the left and right boxes.
func (m Model) paneWidths() (left, right int) {
	w := m.totalWidth()
	if !m.sideBySide() {
		return w, w
	}
	left = min(40, max(28, w/3))
	return left, w - left
}

// fit cuts s to w columns.
func fit(s string, w int) string {
	if w < 1 {
		return ""
	}
	return runewidth.Truncate(s, w, "…")
}

// leftContent returns the lines inside the project box and the line index of
// each visible project.
func (m Model) leftContent() (lines []string, rowLine []int) {
	lw, _ := m.paneWidths()
	inner := lw - boxChrome
	lines = []string{heading("Projects", m.focus == focusProjects)}
	if m.filter != "" || m.prompt == promptFilter {
		lines = append(lines, dimStyle.Render(fit("  filter: "+m.filter, inner)))
	}
	list := m.visibleProjects()
	switch {
	case !m.loaded:
		lines = append(lines, dimStyle.Render("  loading"))
	case len(m.projects) == 0:
		lines = append(lines, dimStyle.Render("  no projects yet"), dimStyle.Render("  Press a to add one"))
	case len(list) == 0:
		lines = append(lines, dimStyle.Render("  no project matches"))
	}
	for i, p := range list {
		// While a project opens, Neko takes the place of its session count.
		count, tail := fmt.Sprint(m.sessionCount(p)), ""
		if p.Name == m.opening {
			count, tail = "", "  "+neko.render(m.step(0))
		}
		room := inner - 2 - len(count) - lipgloss.Width(tail) - 1
		name := fit(p.Name, room)
		pad := strings.Repeat(" ", max(1, inner-2-runewidth.StringWidth(name)-len(count)-lipgloss.Width(tail)))
		if tail != "" {
			pad = ""
		}
		rowLine = append(rowLine, len(lines))
		lines = append(lines, row(m.focus == focusProjects && i == m.projectCursor, name+pad+count+tail))
	}
	return lines, rowLine
}

// rightContent returns the lines inside the detail box and the line index of
// each visible session.
func (m Model) rightContent() (lines []string, sessionLine []int) {
	_, rw := m.paneWidths()
	inner := rw - boxChrome
	lines = []string{heading("Details", m.focus == focusSessions)}
	if art := m.spriteLines(); art != nil {
		lines = append(lines, art...)
		lines = append(lines, "")
	}
	p, ok := m.current()
	if ok {
		lines = append(lines,
			"  folder "+fit(p.Path, inner-9),
			"  remote-control "+onOff(p.RemoteControl),
		)
	} else {
		lines = append(lines, dimStyle.Render("  select a project"))
	}
	list, own := m.visibleSessions()
	lines = append(lines, "", dimStyle.Render("Sessions"))
	if !m.loaded {
		lines = append(lines, dimStyle.Render("  loading"))
	} else if own == 0 {
		lines = append(lines, dimStyle.Render("  no sessions"))
	}
	for i, s := range list {
		if i == own && own < len(list) {
			lines = append(lines, "", dimStyle.Render("Other sessions"))
		}
		text := fmt.Sprintf("%s %s  %s", m.face(s), s.Name, s.Status)
		if i >= own {
			text += "  " + fit(s.Repo, max(8, inner-lipgloss.Width(text)-4))
		}
		sessionLine = append(sessionLine, len(lines))
		lines = append(lines, row(m.focus == focusSessions && i == m.sessionCursor, text))
	}
	lines = append(lines, m.ghostRows()...)
	return lines, sessionLine
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// panes draws the project box and the detail box.
func (m Model) panes() string {
	ll, _ := m.leftContent()
	rl, _ := m.rightContent()
	lw, rw := m.paneWidths()
	if !m.sideBySide() {
		return lipgloss.JoinVertical(lipgloss.Left,
			boxStyle.Width(lw).Render(strings.Join(ll, "\n")),
			boxStyle.Width(rw).Render(strings.Join(rl, "\n")))
	}
	h := max(len(ll), len(rl)) + 2
	return lipgloss.JoinHorizontal(lipgloss.Top,
		boxStyle.Width(lw).Height(h).Render(strings.Join(ll, "\n")),
		boxStyle.Width(rw).Height(h).Render(strings.Join(rl, "\n")))
}

// rightTop is the screen row of the top border of the detail box.
func (m Model) rightTop() int {
	if m.sideBySide() {
		return paneTop
	}
	ll, _ := m.leftContent()
	return paneTop + len(ll) + 2
}

// projectRowY is the screen row of the i-th visible project.
func (m Model) projectRowY(i int) int {
	_, rows := m.leftContent()
	if i < 0 || i >= len(rows) {
		return -1
	}
	return paneTop + 1 + rows[i]
}

// sessionRowY is the screen row of the i-th visible session.
func (m Model) sessionRowY(i int) int {
	_, rows := m.rightContent()
	if i < 0 || i >= len(rows) {
		return -1
	}
	return m.rightTop() + 1 + rows[i]
}

// paneAt names the pane under a screen cell, or focusPast when none is.
func (m Model) paneAt(x, y int) focus {
	if m.sideBySide() {
		lw, _ := m.paneWidths()
		switch {
		case y < paneTop:
			return focusPast
		case x < lw:
			return focusProjects
		}
		return focusSessions
	}
	ll, _ := m.leftContent()
	rr, _ := m.rightContent()
	switch {
	case y >= paneTop && y < paneTop+len(ll)+2:
		return focusProjects
	case y >= m.rightTop() && y < m.rightTop()+len(rr)+2:
		return focusSessions
	}
	return focusPast
}

// mouseLive reports whether the screen shows the panes with no prompt over them.
func (m Model) mouseLive() bool {
	return m.focus != focusPast && !m.showHelp && m.prompt == promptNone &&
		m.confirmRemove == "" && m.confirmClose == "" && !m.confirmUpdate
}

// onClick selects the row under a left click and focuses its pane.
func (m Model) onClick(ms tea.Mouse) Model {
	if ms.Button != tea.MouseLeft || !m.mouseLive() {
		return m
	}
	switch m.paneAt(ms.X, ms.Y) {
	case focusProjects:
		m.focus = focusProjects
		_, rows := m.leftContent()
		for i := range rows {
			if m.projectRowY(i) == ms.Y {
				m.moveProject(i - m.projectCursor)
			}
		}
	case focusSessions:
		m.focus = focusSessions
		_, rows := m.rightContent()
		for i := range rows {
			if m.sessionRowY(i) == ms.Y {
				m.sessionCursor = i
			}
		}
	}
	return m
}

// onWheel moves the cursor of the pane under the pointer.
func (m Model) onWheel(ms tea.Mouse) Model {
	if !m.mouseLive() {
		return m
	}
	d := 0
	switch ms.Button {
	case tea.MouseWheelUp:
		d = -1
	case tea.MouseWheelDown:
		d = 1
	default:
		return m
	}
	switch m.paneAt(ms.X, ms.Y) {
	case focusProjects:
		m.moveProject(d)
	case focusSessions:
		list, _ := m.visibleSessions()
		m.sessionCursor = clamp(m.sessionCursor+d, len(list))
	}
	return m
}

// spriteMinRows is the smallest window height that shows a sprite.
const spriteMinRows = 24

// spriteLines draws the sprite at the top of the right pane. It returns nil
// when the window is smaller than spriteMinRows rows or 80 columns, before the
// first size message, or when no character has a turn.
func (m Model) spriteLines() []string {
	if m.height < spriteMinRows || !m.sideBySide() {
		return nil
	}
	style, p, ok := m.spritePose()
	if !ok || p.art == nil {
		return nil
	}
	out := make([]string, len(p.art))
	for i, l := range p.art {
		out[i] = "  " + style.Render(l)
	}
	return out
}

// spritePose picks what the sprite shows. A running Hamu or Piyo comes first.
// Otherwise the sprite follows the session under the cursor.
func (m Model) spritePose() (lipgloss.Style, pose, bool) {
	step := m.step(0)
	action := func(c character) (lipgloss.Style, pose, bool) {
		return c.style, c.poses[step%len(c.poses)], true
	}
	switch {
	case m.updating:
		return action(piyoEgg)
	case m.hatch > 0:
		return action(piyoChick)
	case m.storing == 1:
		return action(hamuStore)
	case m.storing == 2:
		return action(hamuFree)
	}
	list, _ := m.visibleSessions()
	if m.sessionCursor < 0 || m.sessionCursor >= len(list) {
		return lipgloss.Style{}, pose{}, false
	}
	s := list[m.sessionCursor]
	if w, ok := m.waves[s.Name]; ok {
		return byeWave.style, byeWave.poses[(waveTicks-w.left)%len(byeWave.poses)], true
	}
	style, p := m.look(s)
	return style, p, true
}
