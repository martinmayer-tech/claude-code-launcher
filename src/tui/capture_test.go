package tui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// sizeMsg builds the window size message.
func sizeMsg(w, h int) tea.Msg { return tea.WindowSizeMsg{Width: w, Height: h} }

// frameText returns the text that the model draws.
func frameText(m Model) string { return m.View() }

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
	return states
}

// TestCaptureFrames writes the text of each TUI state when CCL_CAPTURE_DIR and
// CCL_CAPTURE_PREFIX are set. It is a dev tool for the before and after images.
func TestCaptureFrames(t *testing.T) {
	dir, prefix := os.Getenv("CCL_CAPTURE_DIR"), os.Getenv("CCL_CAPTURE_PREFIX")
	if dir == "" || prefix == "" {
		t.Skip("set CCL_CAPTURE_DIR and CCL_CAPTURE_PREFIX to capture frames")
	}
	lipgloss.SetColorProfile(termenv.ANSI256)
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
