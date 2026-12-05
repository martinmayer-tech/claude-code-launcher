package tui

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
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
	two.defaultName = "gamma"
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

	addSpriteStates(states, motion)
	addColourStates(states)
	return states
}

// addColourStates adds the dark and light variants of the main screens, and
// one plain screen for NO_COLOR.
func addColourStates(states map[string]Model) {
	for _, name := range []string{"two-panes", "sessions-focus", "statuses", "help", "past", "filter"} {
		m := states[name]
		m.version = "0.25.0"
		dark, _ := m.Update(tea.BackgroundColorMsg{Color: color.Black})
		light, _ := m.Update(tea.BackgroundColorMsg{Color: color.White})
		states["dark-"+name] = dark.(Model)
		states["light-"+name] = light.(Model)
	}
	plain := states["two-panes"]
	plain.version = "0.25.0"
	plain.theme = newTheme(true, true)
	states["plain-two-panes"] = plain
}

// addSpriteStates adds the sprite pane, each character pose, and the rows out
// of step. Each state sets the animation counters of the model by hand.
func addSpriteStates(states map[string]Model, motion func(*fakeBackend) Model) {
	one := func(status string) *fakeBackend {
		f := newFake()
		f.sessions = []Session{{Name: "alpha", Repo: "/p/alpha", Status: status, RemoteControl: true}}
		return f
	}
	sprite := func(status string) Model { return motion(one(status)) }
	states["sprite-happy"] = sprite("running")
	stretch := sprite("running")
	stretch.beat = beatFor("alpha", 4)
	stretch.burst = burstTicks - 3
	states["sprite-happy-stretch"] = stretch
	yawn := sprite("running")
	yawn.beat = beatFor("alpha", 3)
	yawn.burst = burstTicks - 3
	states["sprite-happy-yawn"] = yawn
	bounce := sprite("running")
	bounce.beat = beatFor("alpha", 1)
	bounce.burst = burstTicks - 3
	states["sprite-happy-bounce"] = bounce
	states["sprite-sleepy"] = sprite("waiting")
	states["sprite-dizzy"] = sprite("window-lost")
	states["sprite-exited"] = sprite("exited")
	for name, tr := range map[string]struct {
		from, to string
		tick     int
	}{
		"sprite-falling-asleep": {"running", "waiting", 3},
		"sprite-waking":         {"waiting", "running", 3},
		"sprite-exit-wave":      {"running", "exited", 1},
	} {
		m := sprite(tr.from)
		first, _ := newTransition(tr.from, tr.to)
		m.sessions[0].Status = tr.to
		m.trans = map[string]transition{"alpha": withLeft(first, len(first.char.poses)-tr.tick)}
		states[name] = m
	}
	store := sprite("running")
	store.storing, store.frame, store.status = 1, 4, "snapshot running"
	states["sprite-hamu-store"] = store
	free := sprite("running")
	free.storing, free.frame, free.status = 2, 4, "restore running"
	states["sprite-hamu-free"] = free
	egg := sprite("running")
	egg.updating, egg.frame, egg.status = true, 3, "Started update job 1."
	states["sprite-piyo-egg"] = egg
	chick := sprite("running")
	chick.hatch, chick.frame, chick.status = hatchTicks, 2, "Claude Code upgraded."
	states["sprite-piyo-chick"] = chick
	small := sprite("running")
	next, _ := small.Update(sizeMsg(100, 23))
	states["sprite-hidden-short"] = next.(Model)

	rows := newFake()
	rows.sessions = []Session{
		{Name: "alpha", Repo: "/p/alpha", Status: "running"},
		{Name: "alpha-docs", Repo: "/p/alpha", Status: "running"},
		{Name: "alpha-test", Repo: "/p/alpha", Status: "waiting"},
		{Name: "alpha-lint", Repo: "/p/alpha", Status: "waiting"},
		{Name: "alpha-old", Repo: "/p/alpha", Status: "window-lost"},
	}
	step := motion(rows)
	step.beat, step.burst, step.frame = beatFor("alpha", 2), burstTicks-2, 2
	states["rows-out-of-step"] = step
}

// beatFor finds the first beat on which the session picks the idle action.
func beatFor(name string, action int) int {
	for b := 1; ; b++ {
		if int(mix(seedOf(name), b)%uint32(len(mochiHappy.actions))) == action {
			return b
		}
	}
}

// withLeft returns a transition with the given number of ticks left.
func withLeft(t transition, left int) transition {
	t.left = left
	return t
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

func TestCaptureStatesShowTheSprites(t *testing.T) {
	states := captureStates(t)
	for name, m := range states {
		if !strings.HasPrefix(name, "sprite-") || name == "sprite-hidden-short" {
			continue
		}
		if !strings.Contains(m.text(), ".---") && !strings.Contains(m.text(), ".~~~") {
			t.Errorf("state %s shows no sprite:\n%s", name, m.text())
		}
	}
	if strings.Contains(states["sprite-hidden-short"].text(), ".---------.") {
		t.Error("the short window must hide the sprite")
	}
}

func TestCaptureStatesShowBothVariants(t *testing.T) {
	states := captureStates(t)
	for _, name := range []string{"two-panes", "sessions-focus", "statuses", "help", "past", "filter"} {
		dark, light := frameText(states["dark-"+name]), frameText(states["light-"+name])
		if dark == light {
			t.Errorf("%s draws the same in both variants", name)
		}
		if !strings.Contains(states["dark-"+name].text(), "ccl 0.25.0") {
			t.Errorf("%s shows no version in the header", name)
		}
	}
	plain := frameText(states["plain-two-panes"])
	if stripColour(plain) != plain {
		t.Error("the plain state holds a colour code")
	}
}
