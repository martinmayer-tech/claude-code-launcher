package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/mattn/go-runewidth"
)

// windowed starts the model at a fixed window size.
func windowed(t *testing.T, b Backend) Model {
	t.Helper()
	m := started(t, b)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return next.(Model)
}

// find returns the cell of the first character of s on the plain screen.
func find(t *testing.T, m Model, s string) (x, y int) {
	t.Helper()
	for i, line := range strings.Split(m.text(), "\n") {
		if at := strings.Index(line, s); at >= 0 {
			return runewidth.StringWidth(line[:at]), i
		}
	}
	t.Fatalf("%q is not on the screen:\n%s", s, m.text())
	return 0, 0
}

func mouse(x, y int) tea.Mouse { return tea.Mouse{X: x, Y: y, Button: tea.MouseLeft} }

func down(m Model, x, y int) Model {
	next, cmd := m.Update(tea.MouseClickMsg(mouse(x, y)))
	return run(next.(Model), cmd)
}

func drag(m Model, x, y int) Model {
	next, cmd := m.Update(tea.MouseMotionMsg(mouse(x, y)))
	return run(next.(Model), cmd)
}

func up(m Model, x, y int) Model {
	next, cmd := m.Update(tea.MouseReleaseMsg(mouse(x, y)))
	return run(next.(Model), cmd)
}

// selectText drags over n cells from the first character of s.
func selectText(t *testing.T, m Model, s string, n int) Model {
	t.Helper()
	x, y := find(t, m, s)
	m = down(m, x, y)
	m = drag(m, x+n-1, y)
	return up(m, x+n-1, y)
}

func TestReq002ADragCopiesTheTextUnderIt(t *testing.T) {
	b := newFake()
	m := selectText(t, windowed(t, b), "/p/alpha", len("/p/alpha"))
	if len(b.copied) != 1 || b.copied[0] != "/p/alpha" {
		t.Fatalf("copied = %q", b.copied)
	}
	if m.status != "8 characters copied" {
		t.Fatalf("status = %q", m.status)
	}
}

func TestReq002OneCharacterReadsInTheSingular(t *testing.T) {
	b := newFake()
	m := windowed(t, b)
	x, y := find(t, m, "/p/alpha")
	m = down(m, x-1, y)
	m = drag(m, x, y)
	m = up(m, x, y)
	if len(b.copied) != 1 || b.copied[0] != "/" || m.status != "1 character copied" {
		t.Fatalf("copied = %q, status = %q", b.copied, m.status)
	}
}

func TestReq002ADragWorksInEveryView(t *testing.T) {
	views := map[string]struct {
		keys []string
		text string
	}{
		"help":   {[]string{"?"}, "snapshot"},
		"past":   {[]string{"r"}, "fix the bug"},
		"prompt": {[]string{"a"}, "folder path"},
		"footer": {nil, "quit"},
		"panes":  {nil, "Projects"},
	}
	for name, v := range views {
		t.Run(name, func(t *testing.T) {
			b := newFake()
			m := press(windowed(t, b), v.keys...)
			selectText(t, m, v.text, len(v.text))
			if len(b.copied) != 1 || b.copied[0] != v.text {
				t.Fatalf("copied = %q, want %q", b.copied, v.text)
			}
		})
	}
}

func TestReq002ADragMayRunOverSeveralLines(t *testing.T) {
	b := newFake()
	m := windowed(t, b)
	x, y := find(t, m, "Projects")
	m = down(m, x, y)
	m = drag(m, x+3, y+1)
	up(m, x+3, y+1)
	if len(b.copied) != 1 || !strings.Contains(b.copied[0], "\n") {
		t.Fatalf("copied = %q", b.copied)
	}
	for _, line := range strings.Split(b.copied[0], "\n") {
		if line != strings.TrimRight(line, " ") {
			t.Fatalf("line %q keeps trailing spaces", line)
		}
	}
}

func TestReq002AClickWithNoMotionOnlySelectsARow(t *testing.T) {
	b := newFake()
	m := windowed(t, b)
	x, y := find(t, m, "beta")
	m = down(m, x, y)
	m = up(m, x, y)
	if m.projectCursor != 1 || len(b.copied) != 0 || b.count("copy") != 0 {
		t.Fatalf("cursor = %d, copied = %q", m.projectCursor, b.copied)
	}
}

func TestReq002TheSelectionShowsInReverseVideo(t *testing.T) {
	m := windowed(t, newFake())
	plain := m.text()
	x, y := find(t, m, "/p/alpha")
	m = down(m, x, y)
	m = drag(m, x+7, y)
	if !strings.Contains(m.View().Content, "\x1b[7m") {
		t.Fatalf("no reverse video while dragging")
	}
	if m.text() != plain {
		t.Fatalf("the overlay changed the plain text")
	}
}

func TestReq002APressAloneDrawsNoSelection(t *testing.T) {
	m := windowed(t, newFake())
	x, y := find(t, m, "beta")
	m = down(m, x, y)
	if strings.Contains(m.View().Content, "\x1b[7m") {
		t.Fatal("a press alone drew a selection")
	}
}

func TestReq002ADragBackwardsCopiesTheSameText(t *testing.T) {
	b := newFake()
	m := windowed(t, b)
	x, y := find(t, m, "/p/alpha")
	m = down(m, x+7, y)
	m = drag(m, x, y)
	up(m, x, y)
	if len(b.copied) != 1 || b.copied[0] != "/p/alpha" {
		t.Fatalf("copied = %q", b.copied)
	}
}

func TestReq002AKeyClearsTheSelection(t *testing.T) {
	m := selectText(t, windowed(t, newFake()), "/p/alpha", 8)
	if !m.sel.moved() {
		t.Fatal("the selection should stay after the release")
	}
	m = press(m, "down")
	if m.sel.moved() {
		t.Fatal("a key press should clear the selection")
	}
}

func TestReq002ACopyErrorShowsOnTheStatusLine(t *testing.T) {
	b := newFake()
	b.copyErr = errors.New("no pbcopy")
	m := selectText(t, windowed(t, b), "/p/alpha", 8)
	if !strings.Contains(m.status, "error: no pbcopy") {
		t.Fatalf("status = %q", m.status)
	}
}

func TestReq002CKeepsClosingASession(t *testing.T) {
	b := newFake()
	m := press(windowed(t, b), "tab", "c")
	if !strings.Contains(m.status, "close alpha?") || len(b.copied) != 0 {
		t.Fatalf("status = %q", m.status)
	}
}

func TestReq002ABlankDragCopiesNothing(t *testing.T) {
	b := newFake()
	m := windowed(t, b)
	m = down(m, 90, 25)
	m = drag(m, 95, 25)
	up(m, 95, 25)
	if len(b.copied) != 0 {
		t.Fatalf("copied = %q", b.copied)
	}
}

func TestReq002MotionWithNoPressSelectsNothing(t *testing.T) {
	m := drag(windowed(t, newFake()), 10, 3)
	if m.sel.moved() {
		t.Fatal("motion alone started a selection")
	}
	m = up(m, 10, 3)
	if m.sel.moved() {
		t.Fatal("a release alone started a selection")
	}
}

func TestReq002APointerOutsideTheWindowClampsToTheScreen(t *testing.T) {
	b := newFake()
	m := windowed(t, b)
	x, y := find(t, m, "quit")
	m = down(m, x, y)
	m = drag(m, 500, 500)
	up(m, 500, 500)
	if len(b.copied) != 1 || !strings.HasPrefix(b.copied[0], "quit") {
		t.Fatalf("copied = %q", b.copied)
	}
}

func TestReq002PlainModeKeepsTheReverseAttribute(t *testing.T) {
	noTick(t)
	m := New(newFake(), WithPlain(true))
	m = run(m, m.Init())
	m.sel = selection{anchorX: 0, anchorY: 0, x: 3, y: 0, dragging: true}
	if !strings.Contains(m.View().Content, "\x1b[7m") {
		t.Fatal("plain mode lost the selection")
	}
}

func TestReq002ADragLeavesTheRowSelectionAlone(t *testing.T) {
	b := newFake()
	m := windowed(t, b)
	x, y := find(t, m, "beta")
	m = down(m, x, y)
	m = drag(m, x+3, y)
	m = up(m, x+3, y)
	if m.projectCursor != 0 || m.focus != focusProjects || len(b.copied) != 1 || b.copied[0] != "beta" {
		t.Fatalf("cursor = %d, focus = %v, copied = %q", m.projectCursor, m.focus, b.copied)
	}
}
