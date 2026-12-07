package tui

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"
)

// escapeCodes matches the escape sequences that lipgloss writes.
var escapeCodes = regexp.MustCompile(`\x1b\[[0-9;:?]*[ -/]*[@-~]`)

// stripCodes removes every escape sequence from s.
func stripCodes(s string) string { return escapeCodes.ReplaceAllString(s, "") }

// cells is the width of s in terminal cells, with escape sequences ignored.
func cells(s string) int { return runewidth.StringWidth(stripCodes(s)) }

// cutPlain returns the characters of plain text s whose first cell lies in
// [from, to).
func cutPlain(s string, from, to int) string {
	var b strings.Builder
	col := 0
	for _, r := range s {
		if col >= from && col < to {
			b.WriteRune(r)
		}
		col += runewidth.RuneWidth(r)
	}
	return b.String()
}

// reverseCells turns reverse video on for the cells of s in [from, to). It
// keeps every escape sequence, and it turns reverse on again after each one,
// because a colour reset would end it.
func reverseCells(s string, from, to int) string {
	const on, off = "\x1b[7m", "\x1b[27m"
	var b strings.Builder
	col, lit := 0, false
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if loc := escapeCodes.FindStringIndex(s[i:]); loc != nil && loc[0] == 0 {
				b.WriteString(s[i : i+loc[1]])
				if lit {
					b.WriteString(on)
				}
				i += loc[1]
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		in := col >= from && col < to
		switch {
		case in && !lit:
			b.WriteString(on)
		case !in && lit:
			b.WriteString(off)
		}
		lit = in
		b.WriteString(s[i : i+size])
		col += runewidth.RuneWidth(r)
		i += size
	}
	if lit {
		b.WriteString(off)
	}
	return b.String()
}

// selection is the text that a mouse drag selects. It runs from the anchor,
// where the left press landed, to the pointer.
type selection struct {
	anchorX, anchorY int
	x, y             int
	// dragging is true from the press until the release.
	dragging bool
	// focus and the two cursors are the state before the press. A drag
	// restores them, because a drag selects text and leaves the rows alone.
	focus                        focus
	projectCursor, sessionCursor int
	restored                     bool
}

// moved reports whether the pointer sits off the anchor.
func (s selection) moved() bool { return s.anchorX != s.x || s.anchorY != s.y }

// span orders the two ends in reading order.
func (s selection) span() (x0, y0, x1, y1 int) {
	x0, y0, x1, y1 = s.anchorX, s.anchorY, s.x, s.y
	if y1 < y0 || (y1 == y0 && x1 < x0) {
		x0, y0, x1, y1 = x1, y1, x0, y0
	}
	return x0, y0, x1, y1
}

// columns is the cell range [from, to) that the selection covers on line y
// of a line that is w cells wide. It is empty when the line lies outside.
func (s selection) columns(y, w int) (from, to int) {
	x0, y0, x1, y1 := s.span()
	if y < y0 || y > y1 {
		return 0, 0
	}
	from, to = 0, w
	if y == y0 {
		from = x0
	}
	if y == y1 {
		to = min(w, x1+1)
	}
	return min(from, w), max(from, to)
}

// copiedMsg ends a copy.
type copiedMsg struct {
	count int
	err   error
}

// onPress starts a selection at the cell of a left press.
func (m Model) onPress(ms tea.Mouse) Model {
	if ms.Button != tea.MouseLeft {
		return m
	}
	prior := selection{focus: m.focus, projectCursor: m.projectCursor, sessionCursor: m.sessionCursor}
	m = m.onClick(ms)
	prior.anchorX, prior.anchorY, prior.x, prior.y, prior.dragging = ms.X, ms.Y, ms.X, ms.Y, true
	m.sel = prior
	return m
}

// onDrag moves the pointer end of the selection.
func (m Model) onDrag(ms tea.Mouse) Model {
	if !m.sel.dragging {
		return m
	}
	m.sel.x, m.sel.y = max(0, ms.X), max(0, ms.Y)
	if m.sel.moved() && !m.sel.restored {
		m.focus, m.projectCursor, m.sessionCursor = m.sel.focus, m.sel.projectCursor, m.sel.sessionCursor
		m.sel.restored = true
	}
	return m
}

// onRelease ends a drag. A drag that moved copies its text through the
// backend. A release on the anchor clears the selection and copies nothing.
func (m Model) onRelease(ms tea.Mouse) (tea.Model, tea.Cmd) {
	if !m.sel.dragging {
		return m, nil
	}
	m = m.onDrag(ms)
	m.sel.dragging = false
	if !m.sel.moved() {
		m.sel = selection{}
		return m, nil
	}
	text := m.selectedText()
	if text == "" {
		m.sel = selection{}
		return m, nil
	}
	b := m.backend
	return m, func() tea.Msg {
		return copiedMsg{count: utf8.RuneCountInString(text), err: b.Copy(text)}
	}
}

// onCopied reports the result of a copy on the status line.
func (m Model) onCopied(msg copiedMsg) Model {
	switch {
	case msg.err != nil:
		m.status = "error: " + msg.err.Error()
	case msg.count == 1:
		m.status = "1 character copied"
	default:
		m.status = strconv.Itoa(msg.count) + " characters copied"
	}
	return m
}

// screenLines is the screen as lines of plain text, one for each row.
func (m Model) screenLines() []string {
	return strings.Split(stripCodes(m.baseScreen()), "\n")
}

// selectedText is the plain text under the selection. Each line loses its
// trailing spaces.
func (m Model) selectedText() string {
	lines := m.screenLines()
	_, y0, _, y1 := m.sel.span()
	var out []string
	for y := y0; y <= y1 && y < len(lines); y++ {
		from, to := m.sel.columns(y, cells(lines[y]))
		out = append(out, strings.TrimRight(cutPlain(lines[y], from, to), " "))
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// withSelection draws the selected cells of screen in reverse video.
func (m Model) withSelection(screen string) string {
	if !m.sel.moved() {
		return screen
	}
	lines := strings.Split(screen, "\n")
	for y, line := range lines {
		from, to := m.sel.columns(y, cells(line))
		if from < to {
			lines[y] = reverseCells(line, from, to)
		}
	}
	return strings.Join(lines, "\n")
}
