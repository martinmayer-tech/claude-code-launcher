package tui

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// text is the screen without styling. Bubble Tea v2 always emits colour codes,
// where v1 emitted none in a test, so the assertions read the plain text.
func (m Model) text() string { return styleCodes.ReplaceAllString(m.View().Content, "") }

// styleCodes matches the colour and style codes that lipgloss writes.
var styleCodes = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// fakeBackend records each call and returns canned data.
type fakeBackend struct {
	mu             sync.Mutex
	projects       []Project
	sessions       []Session
	past           []PastSession
	sessionsErr    error
	openErr        error
	focusErr       error
	updateErr      error
	updateState    UpdateState
	projectErr     error
	trustErr       error
	defaultName    string
	defaultNameErr error
	calls          []string
	clipboard      string
	copied         []string
	copyErr        error
	pasteErr       error
	notifyOff      bool
	notifyErr      error
	notices        []string
	git            map[string]GitState
}

func (f *fakeBackend) record(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, s)
}

func (f *fakeBackend) count(s string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == s {
			n++
		}
	}
	return n
}

func (f *fakeBackend) Projects() ([]Project, error) { return f.projects, nil }

func (f *fakeBackend) Sessions() ([]Session, error) {
	f.record("sessions")
	return f.sessions, f.sessionsErr
}

func (f *fakeBackend) GitStates([]string) map[string]GitState {
	f.record("git")
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.git
}

func (f *fakeBackend) PastSessions(project string) ([]PastSession, error) {
	f.record("past " + project)
	return f.past, nil
}

func (f *fakeBackend) Open(project string) (string, error) {
	f.record("open " + project)
	return "opened " + project, f.openErr
}

func (f *fakeBackend) Resume(project, id string) (string, error) {
	f.record("resume " + project + " " + id)
	return "resumed " + id, nil
}

func (f *fakeBackend) Close(name string) (string, error) {
	f.record("close " + name)
	return "closed " + name, nil
}

func (f *fakeBackend) Focus(name string) (string, error) {
	f.record("focus " + name)
	return "Brought session " + name + " to the front.", f.focusErr
}

func (f *fakeBackend) FocusExternal(pid int) (string, error) {
	f.record(fmt.Sprintf("focus-external %d", pid))
	return fmt.Sprintf("Brought session external-%d to the front.", pid), nil
}

func (f *fakeBackend) DropOld() error {
	f.record("drop-old")
	return nil
}

func (f *fakeBackend) Forget(name string) (string, error) {
	f.record("forget " + name)
	return "removed " + name, nil
}

func (f *fakeBackend) NotifyEnabled() bool { return !f.notifyOff }

func (f *fakeBackend) Notify(title, text string) error {
	f.record("notify " + text)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notices = append(f.notices, title+": "+text)
	return f.notifyErr
}

func (f *fakeBackend) Snapshot() (string, error) {
	f.record("snapshot")
	return "snapshot done", nil
}

func (f *fakeBackend) Restore() (string, error) {
	f.record("restore")
	return "restore done", nil
}

func (f *fakeBackend) Update() (string, error) {
	f.record("update")
	return "update started", f.updateErr
}

func (f *fakeBackend) UpdateStatus(time.Time) (UpdateState, error) {
	f.record("update-status")
	return f.updateState, nil
}

func (f *fakeBackend) Copy(text string) error {
	f.mu.Lock()
	f.copied = append(f.copied, text)
	f.mu.Unlock()
	f.record("copy")
	return f.copyErr
}

func (f *fakeBackend) Paste() (string, error) {
	f.record("paste")
	return f.clipboard, f.pasteErr
}

func (f *fakeBackend) AddProject(path, name string) (string, error) {
	f.record("add " + path + " " + name)
	return "added " + name, f.projectErr
}

func (f *fakeBackend) AddProjectAfterTrust(path, name string) (string, error) {
	f.record("addtrust " + path + " " + name)
	return "added " + name, f.trustErr
}

func (f *fakeBackend) DefaultName(path string) (string, error) {
	f.record("defaultname " + path)
	if f.defaultName == "" && f.defaultNameErr == nil {
		return filepath.Base(path), nil
	}
	return f.defaultName, f.defaultNameErr
}

func (f *fakeBackend) RemoveProject(name string) (string, error) {
	f.record("remove " + name)
	return "removed " + name, f.projectErr
}

func (f *fakeBackend) RenameProject(oldName, newName string) (string, error) {
	f.record("rename " + oldName + " " + newName)
	return "renamed " + oldName + " to " + newName, f.projectErr
}

func (f *fakeBackend) SetRemoteControl(name string, on bool) (string, error) {
	f.record(fmt.Sprintf("remote %s %t", name, on))
	return "remote control set for " + name, f.projectErr
}

func newFake() *fakeBackend {
	return &fakeBackend{
		projects: []Project{
			{Name: "alpha", Path: "/p/alpha", RemoteControl: true},
			{Name: "beta", Path: "/p/beta"},
		},
		sessions: []Session{{Name: "alpha", Repo: "/p/alpha", Status: "running", RemoteControl: true}},
		past:     []PastSession{{ID: "11111111-1111-1111-1111-111111111111", Title: "fix the bug", LastActive: time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)}},
	}
}

// noTick swaps the timers for commands that end at once. The refresh timer
// records its interval. The git timer records nothing.
func noTick(t *testing.T) *[]time.Duration {
	t.Helper()
	var got []time.Duration
	old := scheduleTick
	scheduleTick = func(d time.Duration) tea.Cmd {
		return func() tea.Msg {
			got = append(got, d)
			return nil
		}
	}
	oldGit := scheduleGit
	scheduleGit = func(time.Duration) tea.Cmd { return nil }
	t.Cleanup(func() {
		scheduleTick = old
		scheduleGit = oldGit
	})
	return &got
}

// run feeds a command's messages back to the model until none remain.
func run(m Model, cmd tea.Cmd) Model {
	queue := []tea.Cmd{cmd}
	for steps := 0; len(queue) > 0 && steps < 200; steps++ {
		c := queue[0]
		queue = queue[1:]
		if c == nil {
			continue
		}
		switch msg := c().(type) {
		case nil:
		case tea.BatchMsg:
			queue = append(queue, msg...)
		default:
			next, nc := m.Update(msg)
			m = next.(Model)
			queue = append(queue, nc)
		}
	}
	return m
}

func keyOf(s string) tea.KeyPressMsg {
	switch s {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	r := []rune(s)
	return tea.KeyPressMsg{Code: r[0], Text: s}
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		next, cmd := m.Update(keyOf(k))
		m = run(next.(Model), cmd)
	}
	return m
}

func started(t *testing.T, b Backend) Model {
	t.Helper()
	noTick(t)
	m := New(b)
	return run(m, m.Init())
}

func TestReq001ListsShowProjectsAndSessions(t *testing.T) {
	m := started(t, newFake())
	v := m.text()
	for _, want := range []string{"alpha", "beta", "/p/alpha", "running", "remote-control on"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
	m = press(m, "down")
	for _, want := range []string{"/p/beta", "remote-control off"} {
		if !strings.Contains(m.text(), want) {
			t.Errorf("the detail pane lacks %q for the second project:\n%s", want, m.text())
		}
	}
}

func TestReq001EmptyStateNamesProjectAdd(t *testing.T) {
	f := &fakeBackend{}
	v := started(t, f).text()
	if !strings.Contains(v, "Press a to add one") {
		t.Errorf("empty view lacks the add hint:\n%s", v)
	}
	if !strings.Contains(v, "no sessions") {
		t.Errorf("empty view lacks the no sessions line:\n%s", v)
	}
}

func TestReq001AnErrorStaysOnScreen(t *testing.T) {
	f := newFake()
	f.sessionsErr = errors.New("window list failed")
	m := started(t, f)
	if !strings.Contains(m.text(), "window list failed") {
		t.Errorf("the status line lacks the error:\n%s", m.text())
	}
	if m.quitting {
		t.Error("the model quit after an error")
	}
}

func TestReq001TabAndArrowsMoveTheSelection(t *testing.T) {
	m := started(t, newFake())
	m = press(m, "down")
	if m.projectCursor != 1 {
		t.Errorf("project cursor = %d, want 1", m.projectCursor)
	}
	m = press(m, "down")
	if m.projectCursor != 1 {
		t.Errorf("cursor passed the last row: %d", m.projectCursor)
	}
	m = press(m, "up", "up")
	if m.projectCursor != 0 {
		t.Errorf("cursor passed the first row: %d", m.projectCursor)
	}
	m = press(m, "tab")
	if m.focus != focusSessions {
		t.Errorf("focus = %v, want sessions", m.focus)
	}
	m = press(m, "tab")
	if m.focus != focusProjects {
		t.Errorf("focus = %v, want projects", m.focus)
	}
}

func TestReq002OpenCallsTheBackend(t *testing.T) {
	f := newFake()
	m := started(t, f)
	m = press(m, "down", "o")
	if f.count("open beta") != 1 {
		t.Errorf("calls = %v, want one open beta", f.calls)
	}
	if !strings.Contains(m.text(), "opened beta") {
		t.Errorf("the status line lacks the result:\n%s", m.text())
	}
}

func TestReq002AFailedOpenShowsTheError(t *testing.T) {
	f := newFake()
	f.openErr = errors.New("terminal refused")
	m := press(started(t, f), "o")
	if !strings.Contains(m.text(), "terminal refused") {
		t.Errorf("the status line lacks the error:\n%s", m.text())
	}
}

func TestReq002ResumeCallsTheBackend(t *testing.T) {
	f := newFake()
	m := press(started(t, f), "r")
	if f.count("past alpha") != 1 {
		t.Fatalf("calls = %v, want one past alpha", f.calls)
	}
	if !strings.Contains(m.text(), "fix the bug") {
		t.Errorf("the past list lacks the title:\n%s", m.text())
	}
	m = press(m, "enter")
	if f.count("resume alpha 11111111-1111-1111-1111-111111111111") != 1 {
		t.Errorf("calls = %v, want one resume", f.calls)
	}
	if m.focus == focusPast {
		t.Error("the past list stayed open after a resume")
	}
}

func TestReq002EscapeLeavesThePastList(t *testing.T) {
	m := press(started(t, newFake()), "r", "esc")
	if m.focus != focusProjects {
		t.Errorf("focus = %v, want projects", m.focus)
	}
}

func TestReq002NoPastSessionsSaysSo(t *testing.T) {
	f := newFake()
	f.past = nil
	m := press(started(t, f), "r")
	if !strings.Contains(m.text(), "no past sessions") {
		t.Errorf("the view lacks the empty line:\n%s", m.text())
	}
	press(m, "enter")
	if f.count("resume alpha ") != 0 {
		t.Errorf("a resume ran with no session: %v", f.calls)
	}
}

func TestReq003CloseNeedsTwoPresses(t *testing.T) {
	f := newFake()
	m := press(started(t, f), "tab", "c")
	if f.count("close alpha") != 0 {
		t.Fatalf("the first press closed: %v", f.calls)
	}
	if !strings.Contains(m.text(), "press c again") {
		t.Errorf("the status line lacks the prompt:\n%s", m.text())
	}
	m = press(m, "c")
	if f.count("close alpha") != 1 {
		t.Errorf("calls = %v, want one close alpha", f.calls)
	}
	if !strings.Contains(m.text(), "closed alpha") {
		t.Errorf("the status line lacks the result:\n%s", m.text())
	}
}

func TestReq003AnotherKeyCancelsTheClose(t *testing.T) {
	f := newFake()
	m := press(started(t, f), "tab", "c", "x")
	if f.count("close alpha") != 0 {
		t.Errorf("a cancelled close ran: %v", f.calls)
	}
	press(m, "c")
	if f.count("close alpha") != 0 {
		t.Errorf("a new c closed with no prompt: %v", f.calls)
	}
}

func TestReq003CloseWithNoSessionDoesNothing(t *testing.T) {
	f := &fakeBackend{}
	m := press(started(t, f), "c", "c")
	if len(f.calls) != 2 || f.calls[0] != "drop-old" || f.calls[1] != "sessions" {
		t.Errorf("calls = %v, want only the drop and the load", f.calls)
	}
	if !strings.Contains(m.text(), "no session") {
		t.Errorf("the status line lacks the note:\n%s", m.text())
	}
}

func TestReq004SnapshotAndRestoreCallTheBackend(t *testing.T) {
	f := newFake()
	m := press(started(t, f), "s")
	if f.count("snapshot") != 1 || !strings.Contains(m.text(), "snapshot done") {
		t.Errorf("snapshot: calls = %v", f.calls)
	}
	m = press(m, "R")
	if f.count("restore") != 1 || !strings.Contains(m.text(), "restore done") {
		t.Errorf("restore: calls = %v", f.calls)
	}
}

func TestReq006TheFirstCommandsStartATwoSecondTimer(t *testing.T) {
	got := noTick(t)
	m := New(newFake())
	run(m, m.Init())
	if len(*got) != 1 || (*got)[0] != 2*time.Second {
		t.Errorf("tick intervals = %v, want one 2s", *got)
	}
	if RefreshInterval != 2*time.Second {
		t.Errorf("RefreshInterval = %v", RefreshInterval)
	}
}

func TestReq006ATickReloadsAndSchedulesTheNext(t *testing.T) {
	got := noTick(t)
	f := newFake()
	m := New(f)
	m = run(m, m.Init())
	before := f.count("sessions")
	next, cmd := m.Update(tickMsg{})
	run(next.(Model), cmd)
	if f.count("sessions") != before+1 {
		t.Errorf("session loads = %d, want %d", f.count("sessions"), before+1)
	}
	if len(*got) != 2 {
		t.Errorf("timers scheduled = %d, want 2", len(*got))
	}
}

func TestReq006ATickWhileQuittingStartsNoTimer(t *testing.T) {
	got := noTick(t)
	m := press(started(t, newFake()), "q")
	n := len(*got)
	next, cmd := m.Update(tickMsg{})
	run(next.(Model), cmd)
	if len(*got) != n {
		t.Errorf("a tick scheduled a timer while quitting")
	}
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []string{"q", "ctrl+c"} {
		m := started(t, newFake())
		next, cmd := m.Update(keyOf(k))
		if !next.(Model).quitting || cmd == nil {
			t.Errorf("%s did not quit", k)
		}
	}
	m := press(started(t, newFake()), "r")
	if next, _ := m.Update(keyOf("q")); !next.(Model).quitting {
		t.Error("q did not quit from the past list")
	}
}

func TestWindowSizeAndHelp(t *testing.T) {
	m := started(t, newFake())
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	if m.width != 100 {
		t.Errorf("width = %d", m.width)
	}
	if !strings.Contains(m.text(), "quit") {
		t.Errorf("the footer lacks the key help:\n%s", m.text())
	}
	if (Model{quitting: true}).text() != "" {
		t.Error("a quitting model drew a screen")
	}
}

func TestSessionSelectionClampsAfterAReload(t *testing.T) {
	f := newFake()
	f.sessions = []Session{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	m := press(started(t, f), "tab", "down", "down")
	if m.sessionCursor != 2 {
		t.Fatalf("session cursor = %d", m.sessionCursor)
	}
	f.sessions = f.sessions[:1]
	next, cmd := m.Update(tickMsg{})
	m = run(next.(Model), cmd)
	if m.sessionCursor != 0 {
		t.Errorf("session cursor = %d after the list shrank", m.sessionCursor)
	}
}

func TestRunQuitsOnQ(t *testing.T) {
	noTick(t)
	var out strings.Builder
	if err := Run(newFake(), strings.NewReader("q"), &out, false, "test"); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestRunQuitsOnQWithMotion(t *testing.T) {
	noTick(t)
	spyTimers(t)
	var out strings.Builder
	if err := Run(newFake(), strings.NewReader("q"), &out, true, "test"); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestFullHelpHoldsEveryShortHelpKey(t *testing.T) {
	k := newKeyMap()
	full := map[string]bool{}
	for _, group := range k.FullHelp() {
		for _, b := range group {
			full[b.Help().Key] = true
		}
	}
	for _, b := range append(append(k.projectKeys(), k.sessionKeys()...), k.pastKeys()...) {
		if !full[b.Help().Key] {
			t.Errorf("FullHelp lacks %q", b.Help().Key)
		}
	}
}

func TestReq001TheFirstFrameShowsLoading(t *testing.T) {
	noTick(t)
	v := New(newFake()).text()
	if !strings.Contains(v, "loading") || strings.Contains(v, "ccl project add") || strings.Contains(v, "no sessions") {
		t.Errorf("the first frame should say loading:\n%s", v)
	}
}

var errBoom = errors.New("boom")

func TestReq001UpdateNeedsTwoPresses(t *testing.T) {
	f := newFake()
	m := press(started(t, f), "u")
	if f.count("update") != 0 {
		t.Fatalf("the first press updated: %v", f.calls)
	}
	if !strings.Contains(m.text(), "press u again") {
		t.Errorf("the status line lacks the prompt:\n%s", m.text())
	}
	m = press(m, "u")
	if f.count("update") != 1 {
		t.Errorf("calls = %v, want one update", f.calls)
	}
	if !strings.Contains(m.text(), "update started") {
		t.Errorf("the status line lacks the result:\n%s", m.text())
	}
}

func TestReq001AnotherKeyCancelsTheUpdate(t *testing.T) {
	f := newFake()
	m := press(started(t, f), "u", "x")
	if f.count("update") != 0 || !strings.Contains(m.text(), "update cancelled") {
		t.Errorf("calls = %v\n%s", f.calls, m.text())
	}
	press(m, "u")
	if f.count("update") != 0 {
		t.Errorf("a new u updated with no prompt: %v", f.calls)
	}
}

func TestReq001AFailedUpdateShowsTheErrorAndNoPiyo(t *testing.T) {
	f := newFake()
	f.updateErr = errors.New("a job is open")
	m := press(started(t, f), "u", "u")
	view := m.text()
	if !strings.Contains(view, "error: a job is open") || strings.Contains(view, "( ◯ )") {
		t.Errorf("view:\n%s", view)
	}
	if m.updating {
		t.Error("a failed update left the model updating")
	}
}

func TestReq001PiyoPlaysEggThenHatches(t *testing.T) {
	spyTimers(t)
	f := newFake()
	noTick(t)
	m := New(f, WithMotion(true))
	m = run(m, m.Init())
	m = press(m, "u", "u")
	if f.count("update") != 1 || !strings.Contains(m.text(), "( ◯ )") {
		t.Fatalf("no egg while the job runs: %v\n%s", f.calls, m.text())
	}
	m = run(m, func() tea.Msg { return tickMsg{} })
	if f.count("update-status") != 1 || !strings.Contains(m.text(), "( ◯ )") {
		t.Fatalf("an unfinished job must keep the egg: %v\n%s", f.calls, m.text())
	}
	f.updateState = UpdateState{Done: true, Text: "Claude Code upgraded"}
	m = run(m, func() tea.Msg { return tickMsg{} })
	if !strings.Contains(m.text(), "( •ө• )") || !strings.Contains(m.text(), "Claude Code upgraded") {
		t.Fatalf("no chick after the job:\n%s", m.text())
	}
	m = run(m, func() tea.Msg { return tickMsg{} })
	if f.count("update-status") != 2 {
		t.Errorf("the model polled after the job ended: %v", f.calls)
	}
	m = tickN(m, hatchTicks)
	if strings.Contains(m.text(), "( •ө• )") {
		t.Errorf("Piyo must leave after %d ticks:\n%s", hatchTicks, m.text())
	}
}

func TestReq001AFailedJobShowsTheErrorAndNoChick(t *testing.T) {
	spyTimers(t)
	f := newFake()
	f.updateState = UpdateState{Done: true, Failed: true, Text: "upgrade failed"}
	noTick(t)
	m := New(f, WithMotion(true))
	m = run(m, m.Init())
	m = press(m, "u", "u")
	m = run(m, func() tea.Msg { return tickMsg{} })
	view := m.text()
	if !strings.Contains(view, "error: upgrade failed") || strings.Contains(view, "( •ө• )") {
		t.Errorf("view:\n%s", view)
	}
}

func TestReq001NoPollWithoutAnUpdate(t *testing.T) {
	f := newFake()
	m := started(t, f)
	run(m, func() tea.Msg { return tickMsg{} })
	if f.count("update-status") != 0 {
		t.Errorf("the model polled with no update: %v", f.calls)
	}
}

func TestReq001UpdateKeyAppearsInTheHelpView(t *testing.T) {
	m := started(t, newFake())
	m, _ = upd(m, tea.WindowSizeMsg{Width: 200, Height: 30})
	m = press(m, "?")
	if !strings.Contains(m.text(), "u") || !strings.Contains(m.text(), "update") {
		t.Errorf("the help view lacks the update key:\n%s", m.text())
	}
}

func TestReq001UpdateKeyWhileUpdatingSaysSo(t *testing.T) {
	f := newFake()
	m := press(started(t, f), "u", "u", "u")
	if f.count("update") != 1 || !strings.Contains(m.text(), "update is running") {
		t.Errorf("calls = %v\n%s", f.calls, m.text())
	}
}
