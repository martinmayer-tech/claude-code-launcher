package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// typeText presses each rune of s as its own key.
func typeText(m Model, s string) Model {
	for _, r := range s {
		m = press(m, string(r))
	}
	return m
}

// sizedAt starts a model on a backend and gives it a window of w columns.
func sizedAt(t *testing.T, b Backend, w int) Model {
	t.Helper()
	m := started(t, b)
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
	return next.(Model)
}

func lineIndex(text, want string) int {
	for i, l := range strings.Split(text, "\n") {
		if strings.Contains(l, want) {
			return i
		}
	}
	return -1
}

func twoInAlpha() *fakeBackend {
	f := newFake()
	f.sessions = []Session{
		{Name: "alpha", Repo: "/p/alpha", Status: "running"},
		{Name: "alpha-2", Repo: "/p/alpha", Status: "exited"},
		{Name: "stray", Repo: "/elsewhere", Status: "running"},
	}
	return f
}

func TestReq001LeftPaneShowsSessionCounts(t *testing.T) {
	m := sizedAt(t, twoInAlpha(), 100)
	text := m.text()
	for name, count := range map[string]int{"alpha": 2, "beta": 0} {
		if !regexp.MustCompile(fmt.Sprintf(`%s\s+%d\b`, name, count)).MatchString(text) {
			t.Errorf("the left pane lacks %q with count %d:\n%s", name, count, text)
		}
	}
}

func TestReq001RightPaneShowsTheSelectedProject(t *testing.T) {
	m := sizedAt(t, twoInAlpha(), 100)
	text := m.text()
	for _, want := range []string{"Details", "/p/alpha", "remote-control on", "alpha-2", "Other sessions", "stray"} {
		if !strings.Contains(text, want) {
			t.Errorf("the right pane lacks %q:\n%s", want, text)
		}
	}
	if strings.Index(text, "alpha-2") > strings.Index(text, "Other sessions") {
		t.Errorf("the project's own sessions must come before the other sessions:\n%s", text)
	}
	m = press(m, "down")
	if strings.Contains(m.text(), "alpha-2") || !strings.Contains(m.text(), "/p/beta") {
		t.Errorf("the right pane did not follow the cursor:\n%s", m.text())
	}
}

func TestReq001PanesStackBelow80Columns(t *testing.T) {
	wide := sizedAt(t, twoInAlpha(), 100).text()
	if p, d := lineIndex(wide, "Projects"), lineIndex(wide, "Details"); p != d || p < 0 {
		t.Errorf("at 100 columns the panes must sit side by side (Projects line %d, Details line %d):\n%s", p, d, wide)
	}
	narrow := sizedAt(t, twoInAlpha(), 79).text()
	if p, d := lineIndex(narrow, "Projects"), lineIndex(narrow, "Details"); p < 0 || d <= p {
		t.Errorf("at 79 columns Details must sit below Projects (Projects line %d, Details line %d):\n%s", p, d, narrow)
	}
}

func TestReq002AddFlowCallsTheBackend(t *testing.T) {
	f := newFake()
	f.defaultName = "demo"
	m := sizedAt(t, f, 100)
	m = typeText(press(m, "a"), "/p/demo")
	if !strings.Contains(m.text(), "path") {
		t.Errorf("the path prompt is missing:\n%s", m.text())
	}
	m = press(m, "enter")
	if !strings.Contains(m.text(), "name") || !strings.Contains(m.text(), "demo") {
		t.Errorf("the name prompt must hold the folder name:\n%s", m.text())
	}
	m = press(m, "enter")
	if f.count("add /p/demo demo") != 1 {
		t.Fatalf("calls: %v", f.calls)
	}
	if !strings.Contains(m.text(), "added demo") {
		t.Errorf("the status line lacks the result:\n%s", m.text())
	}
}

func TestReq002NameCanBeEdited(t *testing.T) {
	f := newFake()
	m := sizedAt(t, f, 100)
	m = press(typeText(press(m, "a"), "/p/demo"), "enter", "backspace", "backspace", "backspace", "backspace")
	press(typeText(m, "x"), "enter")
	if f.count("add /p/demo x") != 1 {
		t.Fatalf("calls: %v", f.calls)
	}
}

func TestReq002EscCancelsAndErrorsShow(t *testing.T) {
	f := newFake()
	f.defaultName = "demo"
	m := sizedAt(t, f, 100)
	m = press(typeText(press(m, "a"), "/p/demo"), "esc")
	if f.count("add /p/demo demo") != 0 || strings.Contains(m.text(), "path") {
		t.Errorf("esc must close the prompt and call nothing:\n%s", m.text())
	}
	f.projectErr = fmt.Errorf("project exists")
	m = press(typeText(press(m, "a"), "/p/demo"), "enter", "enter")
	if !strings.Contains(m.text(), "error: project exists") {
		t.Errorf("the status line lacks the error:\n%s", m.text())
	}
}

func TestReq003RemoveAsksThenRemoves(t *testing.T) {
	f := newFake()
	m := press(sizedAt(t, f, 100), "d")
	for _, want := range []string{"alpha", "sessions keep running"} {
		if !strings.Contains(m.text(), want) {
			t.Errorf("the confirmation lacks %q:\n%s", want, m.text())
		}
	}
	if f.count("remove alpha") != 0 {
		t.Fatal("d removed before the confirmation")
	}
	m = press(m, "y")
	if f.count("remove alpha") != 1 || !strings.Contains(m.text(), "removed alpha") {
		t.Errorf("calls: %v\n%s", f.calls, m.text())
	}
}

func TestReq003AnyOtherKeyCancels(t *testing.T) {
	f := newFake()
	m := press(sizedAt(t, f, 100), "d", "n")
	if f.count("remove alpha") != 0 || !strings.Contains(m.text(), "remove cancelled") {
		t.Errorf("calls: %v\n%s", f.calls, m.text())
	}
}

func TestReq003NoProjectSelected(t *testing.T) {
	f := newFake()
	f.projects = nil
	m := press(sizedAt(t, f, 100), "d", "e", "t")
	if !strings.Contains(m.text(), "no project selected") {
		t.Errorf("the status line lacks the hint:\n%s", m.text())
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "remove") || strings.HasPrefix(c, "rename") || strings.HasPrefix(c, "remote") {
			t.Errorf("an empty list called %q", c)
		}
	}
}

func TestReq004RenameFillsTheName(t *testing.T) {
	f := newFake()
	m := press(sizedAt(t, f, 100), "e")
	if !strings.Contains(m.text(), "alpha") {
		t.Fatalf("the rename prompt must hold the current name:\n%s", m.text())
	}
	m = press(m, "backspace", "backspace", "backspace", "backspace", "backspace")
	m = press(typeText(m, "gamma"), "enter")
	if f.count("rename alpha gamma") != 1 || !strings.Contains(m.text(), "renamed alpha to gamma") {
		t.Errorf("calls: %v\n%s", f.calls, m.text())
	}
}

func TestReq004TToggleRemoteControl(t *testing.T) {
	f := newFake()
	m := press(sizedAt(t, f, 100), "t")
	if f.count("remote alpha false") != 1 {
		t.Errorf("alpha is on, so t must turn it off: %v", f.calls)
	}
	press(m, "down", "t")
	if f.count("remote beta true") != 1 {
		t.Errorf("beta is off, so t must turn it on: %v", f.calls)
	}
}

func TestReq004EnterOAndRKeepTheirActions(t *testing.T) {
	f := newFake()
	m := press(sizedAt(t, f, 100), "enter", "o")
	if f.count("open alpha") != 2 {
		t.Errorf("enter and o must each open: %v", f.calls)
	}
	m = press(m, "r")
	if f.count("past alpha") != 1 || m.focus != focusPast {
		t.Errorf("r must list the past sessions: %v", f.calls)
	}
}

func filterFake() *fakeBackend {
	f := newFake()
	f.projects = []Project{
		{Name: "alpha", Path: "/p/alpha"},
		{Name: "beta", Path: "/p/beta"},
		{Name: "alpine", Path: "/p/alpine"},
	}
	f.sessions = nil
	return f
}

func TestReq006FilterNarrowsAsTheHumanTypes(t *testing.T) {
	m := typeText(press(sizedAt(t, filterFake(), 100), "/"), "alp")
	text := m.text()
	if !strings.Contains(text, "alpine") || !strings.Contains(text, "alpha") || strings.Contains(text, "beta") {
		t.Errorf("the filter must keep alpha and alpine and drop beta:\n%s", text)
	}
	text = typeText(m, "i").text()
	if !strings.Contains(text, "alpine") || strings.Contains(text, "alpha") {
		t.Errorf("the list must narrow with each key:\n%s", text)
	}
}

func TestReq006EscClearsTheFilter(t *testing.T) {
	m := press(typeText(press(sizedAt(t, filterFake(), 100), "/"), "alp"), "esc")
	if !strings.Contains(m.text(), "beta") {
		t.Errorf("esc must restore the full list:\n%s", m.text())
	}
	m = press(typeText(press(m, "/"), "alp"), "enter")
	if strings.Contains(m.text(), "beta") {
		t.Errorf("enter must keep the filter:\n%s", m.text())
	}
	m = press(m, "esc")
	if !strings.Contains(m.text(), "beta") {
		t.Errorf("esc must clear a kept filter:\n%s", m.text())
	}
}

func TestReq006KeysActOnTheFilteredRow(t *testing.T) {
	f := filterFake()
	press(typeText(press(sizedAt(t, f, 100), "/"), "alpi"), "enter", "o")
	if f.count("open alpine") != 1 {
		t.Errorf("calls: %v", f.calls)
	}
}

func TestReq007HelpListsEveryKey(t *testing.T) {
	m := press(sizedAt(t, newFake(), 100), "?")
	for _, want := range []string{"add", "remove", "rename", "filter", "snapshot", "restore", "update", "close"} {
		if !strings.Contains(m.text(), want) {
			t.Errorf("the help view lacks %q:\n%s", want, m.text())
		}
	}
	if strings.Contains(press(m, "esc").text(), "snapshot") {
		t.Error("esc must close the help view")
	}
}

func TestReq007FooterShowsTheFocusedPaneKeys(t *testing.T) {
	m := sizedAt(t, newFake(), 200)
	foot := m.footerText()
	for _, want := range []string{"add", "rename", "remove", "filter", "help", "quit"} {
		if !strings.Contains(foot, want) {
			t.Errorf("the project footer lacks %q: %s", want, foot)
		}
	}
	foot = press(m, "tab").footerText()
	if !strings.Contains(foot, "close") || strings.Contains(foot, "add") {
		t.Errorf("the session footer must show close and no add: %s", foot)
	}
}

func threeProjects() *fakeBackend {
	f := newFake()
	f.projects = []Project{{Name: "a", Path: "/p/a"}, {Name: "b", Path: "/p/b"}, {Name: "c", Path: "/p/c"}}
	f.sessions = []Session{{Name: "s1", Repo: "/p/a", Status: "running"}, {Name: "s2", Repo: "/p/a", Status: "running"}}
	return f
}

func click(m Model, x, y int) Model {
	next, cmd := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return run(next.(Model), cmd)
}

func TestReq008ViewEnablesTheMouse(t *testing.T) {
	if got := New(newFake()).View().MouseMode; got != tea.MouseModeCellMotion {
		t.Errorf("mouse mode = %v", got)
	}
}

func TestReq008ClickSelectsAProjectRow(t *testing.T) {
	m := sizedAt(t, threeProjects(), 100)
	m = press(m, "tab")
	m = click(m, 5, 4+2)
	if m.projectCursor != 2 || m.focus != focusProjects {
		t.Errorf("cursor %d focus %v", m.projectCursor, m.focus)
	}
	for i := range 3 {
		if got := click(m, 5, m.projectRowY(i)).projectCursor; got != i {
			t.Errorf("click on row %d gave cursor %d", i, got)
		}
	}
}

func TestReq008ClickSelectsASessionRow(t *testing.T) {
	m := sizedAt(t, threeProjects(), 100)
	m = click(m, 70, m.sessionRowY(1))
	if m.sessionCursor != 1 || m.focus != focusSessions {
		t.Errorf("cursor %d focus %v", m.sessionCursor, m.focus)
	}
}

func TestReq008ClickInAPaneFocusesIt(t *testing.T) {
	m := sizedAt(t, threeProjects(), 100)
	m = click(m, 70, 20)
	if m.focus != focusSessions {
		t.Errorf("focus %v", m.focus)
	}
	m = click(m, 5, 20)
	if m.focus != focusProjects {
		t.Errorf("focus %v", m.focus)
	}
}

func TestReq008StackedPanesHitTestByRow(t *testing.T) {
	m := sizedAt(t, threeProjects(), 79)
	if got := click(m, 5, m.projectRowY(1)).projectCursor; got != 1 {
		t.Errorf("stacked project click gave %d", got)
	}
	m = click(m, 5, m.sessionRowY(1))
	if m.sessionCursor != 1 || m.focus != focusSessions {
		t.Errorf("stacked session click: cursor %d focus %v", m.sessionCursor, m.focus)
	}
}

func TestReq008WheelMovesTheCursorUnderThePointer(t *testing.T) {
	m := sizedAt(t, threeProjects(), 100)
	next, _ := m.Update(tea.MouseWheelMsg{X: 5, Y: 5, Button: tea.MouseWheelDown})
	down := next.(Model)
	if down.projectCursor != 1 {
		t.Errorf("project cursor %d", down.projectCursor)
	}
	next, _ = down.Update(tea.MouseWheelMsg{X: 5, Y: 5, Button: tea.MouseWheelUp})
	if next.(Model).projectCursor != 0 {
		t.Errorf("wheel up must move back")
	}
	next, _ = m.Update(tea.MouseWheelMsg{X: 70, Y: 8, Button: tea.MouseWheelDown})
	if got := next.(Model); got.sessionCursor != 1 || got.projectCursor != 0 {
		t.Errorf("session cursor %d, project cursor %d", got.sessionCursor, got.projectCursor)
	}
}

func TestReq002EmptyPathShowsAnError(t *testing.T) {
	f := newFake()
	m := press(sizedAt(t, f, 100), "a", "enter")
	if !strings.Contains(m.text(), "error: enter a folder path") || strings.Contains(m.text(), "name:") {
		t.Errorf("an empty path must end the prompt with an error:\n%s", m.text())
	}
}

func TestReq003NamePromptHoldsTheBackendDefault(t *testing.T) {
	f := newFake()
	f.defaultName = "ravintio-zero"
	m := press(typeText(press(sizedAt(t, f, 100), "a"), "/p/ravintio/zero"), "enter")
	if got := m.input.value(); got != "ravintio-zero" {
		t.Errorf("name prompt holds %q", got)
	}
	if f.count("default /p/ravintio/zero") != 1 {
		t.Errorf("calls %v", f.calls)
	}
}

func TestReq006NoMatchSaysSoAndKeysWarn(t *testing.T) {
	f := filterFake()
	m := typeText(press(sizedAt(t, f, 100), "/"), "zzz")
	if !strings.Contains(m.text(), "no project matches") {
		t.Errorf("the list lacks the no-match line:\n%s", m.text())
	}
	m = press(m, "enter", "d")
	if !strings.Contains(m.text(), "no project selected") {
		t.Errorf("a key on an empty filtered list must warn:\n%s", m.text())
	}
}

func TestReq007HelpIgnoresOtherKeys(t *testing.T) {
	f := newFake()
	m := press(sizedAt(t, f, 100), "?", "o", "a")
	if f.count("open alpha") != 0 || m.prompt != promptNone || !m.showHelp {
		t.Errorf("the help view must ignore o and a: %v", f.calls)
	}
	if press(m, "?").showHelp {
		t.Error("? must close the help view")
	}
}

func TestReq008ClicksAreIgnoredWhileAPromptIsOpen(t *testing.T) {
	m := press(sizedAt(t, threeProjects(), 100), "a")
	if got := click(m, 5, 6).projectCursor; got != 0 {
		t.Errorf("a click under a prompt moved the cursor to %d", got)
	}
}

func TestFieldEditsText(t *testing.T) {
	var f field
	f.set("abc")
	key := func(s string, mod tea.KeyMod) tea.KeyPressMsg {
		switch s {
		case "left":
			return tea.KeyPressMsg{Code: tea.KeyLeft}
		case "right":
			return tea.KeyPressMsg{Code: tea.KeyRight}
		case "home":
			return tea.KeyPressMsg{Code: tea.KeyHome}
		case "end":
			return tea.KeyPressMsg{Code: tea.KeyEnd}
		case "delete":
			return tea.KeyPressMsg{Code: tea.KeyDelete}
		case "backspace":
			return tea.KeyPressMsg{Code: tea.KeyBackspace}
		}
		if mod != 0 {
			return tea.KeyPressMsg{Code: []rune(s)[0], Mod: mod}
		}
		return tea.KeyPressMsg{Code: []rune(s)[0], Text: s}
	}
	f = f.update(key("left", 0)).update(key("X", 0))
	if f.value() != "abXc" {
		t.Errorf("insert gave %q", f.value())
	}
	f = f.update(key("home", 0)).update(key("delete", 0))
	if f.value() != "bXc" || f.pos != 0 {
		t.Errorf("delete gave %q at %d", f.value(), f.pos)
	}
	f = f.update(key("end", 0)).update(key("backspace", 0))
	if f.value() != "bX" {
		t.Errorf("backspace gave %q", f.value())
	}
	f = f.update(key("right", 0)).update(key("x", tea.ModCtrl))
	if f.value() != "bX" {
		t.Errorf("a control key must not insert: %q", f.value())
	}
	if !strings.Contains(f.view(), "bX") {
		t.Errorf("view lost the text: %q", f.view())
	}
	f = f.update(key("u", tea.ModCtrl))
	if f.value() != "" {
		t.Errorf("ctrl+u must clear the text before the cursor: %q", f.value())
	}
}
