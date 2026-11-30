package tui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// sizeMsg builds the window size message.
func sizeMsg(w, h int) tea.Msg { return tea.WindowSizeMsg{Width: w, Height: h} }

// frameText returns the text that the model draws.
func frameText(m Model) string { return m.View().Content }

// sizeTo gives a model a window of w by h cells.
func sizeTo(m Model, w, h int) Model {
	next, _ := m.Update(sizeMsg(w, h))
	return next.(Model)
}

// captureStates builds one model for each TUI state that the images show.
func captureStates(t *testing.T) map[string]Model {
	t.Helper()
	sized := func(m Model) Model {
		next, _ := m.Update(sizeMsg(100, 30))
		return next.(Model)
	}
	motion := func(f *fakeBackend) Model {
		noTick(t)
		oldAnim, oldBlink := scheduleAnim, scheduleBlink
		scheduleAnim = func(time.Duration) tea.Cmd { return nil }
		scheduleBlink = func(time.Duration) tea.Cmd { return nil }
		t.Cleanup(func() { scheduleAnim, scheduleBlink = oldAnim, oldBlink })
		m := New(f, WithMotion(true))
		return sized(run(m, m.Init()))
	}

	states := map[string]Model{}

	noTick(t)
	states["loading"] = sized(New(newFake()))
	states["empty"] = sized(started(t, &fakeBackend{}))
	states["lists"] = sized(started(t, newFake()))
	states["sessions-focus"] = press(sized(started(t, newFake())), "tab")
	states["past"] = sized(press(started(t, newFake()), "r"))
	states["confirm-close"] = press(sized(started(t, newFake())), "tab", "c")

	failing := newFake()
	failing.sessionsErr = os.ErrNotExist
	states["error"] = sized(started(t, failing))

	opening := motion(newFake())
	opening.opening = "alpha"
	states["opening"] = opening

	snap := motion(newFake())
	snap.storing = 1
	snap.status = "snapshot running"
	states["snapshot"] = snap

	restore := motion(newFake())
	restore.storing = 2
	restore.status = "restore running"
	states["restore"] = restore

	mixed := newFake()
	mixed.sessions = []Session{
		{Name: "alpha", Repo: "/p/alpha", Status: "running", RemoteControl: true},
		{Name: "beta", Repo: "/p/beta", Status: "exited"},
		{Name: "gamma", Repo: "/p/gamma", Status: "window-lost"},
	}
	states["statuses"] = motion(mixed)

	asking := newFake()
	asking.sessions = []Session{
		{Name: "alpha", Repo: "/p/alpha", Status: "running", RemoteControl: true},
		{Name: "beta", Repo: "/p/beta", Status: "waiting"},
		{Name: "gamma", Repo: "/p/gamma", Status: "exited"},
	}
	states["waiting"] = motion(asking)

	two := newFake()
	two.projects = []Project{
		{Name: "alpha", Path: "/Users/me/code/alpha", RemoteControl: true},
		{Name: "alpine", Path: "/Users/me/code/alpine"},
		{Name: "beta", Path: "/Users/me/code/beta"},
	}
	two.sessions = []Session{
		{Name: "alpha", Repo: "/Users/me/code/alpha", Status: "running", RemoteControl: true},
		{Name: "alpha-docs", Repo: "/Users/me/code/alpha", Status: "waiting"},
		{Name: "scratch", Repo: "/tmp/scratch", Status: "running"},
	}
	states["two-panes"] = sized(started(t, two))
	states["add-path"] = typeText(press(sized(started(t, two)), "a"), "~/code/gamma")
	states["add-name"] = press(typeText(press(sized(started(t, two)), "a"), "~/code/gamma"), "enter")
	states["rename"] = press(sized(started(t, two)), "e")
	states["confirm-remove"] = press(sized(started(t, two)), "d")
	states["filter"] = typeText(press(sized(started(t, two)), "/"), "alp")
	states["help"] = press(sized(started(t, two)), "?")
	states["stacked"] = press(sizeTo(started(t, two), 70, 30), "tab")

	states["update-confirm"] = press(sized(started(t, newFake())), "u")

	egg := motion(newFake())
	egg.updating = true
	egg.status = "Started update job 1. Every session closes and reopens."
	states["update-running"] = egg

	chick := motion(newFake())
	chick.hatch = hatchTicks
	chick.status = "Claude Code upgraded from 2.1.331 to 2.1.332. 3 sessions reopened, 0 still open"
	states["update-done"] = chick
	return states
}

// TestCaptureFrames writes the text of each TUI state when CCL_CAPTURE_DIR and
// CCL_CAPTURE_PREFIX are set. It is a dev tool for the before and after images.
func TestCaptureFrames(t *testing.T) {
	dir, prefix := os.Getenv("CCL_CAPTURE_DIR"), os.Getenv("CCL_CAPTURE_PREFIX")
	if dir == "" || prefix == "" {
		t.Skip("set CCL_CAPTURE_DIR and CCL_CAPTURE_PREFIX to capture frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, m := range captureStates(t) {
		path := filepath.Join(dir, prefix+"-"+name+".ansi")
		if err := os.WriteFile(path, []byte(frameText(m)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
