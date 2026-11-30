package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
)

// timers counts the animation and blink timers that a model schedules.
type timers struct{ anim, blink int }

func spyTimers(t *testing.T) *timers {
	t.Helper()
	c := &timers{}
	oldA, oldB := scheduleAnim, scheduleBlink
	scheduleAnim = func(time.Duration) tea.Cmd { c.anim++; return func() tea.Msg { return nil } }
	scheduleBlink = func(time.Duration) tea.Cmd { c.blink++; return func() tea.Msg { return nil } }
	t.Cleanup(func() { scheduleAnim, scheduleBlink = oldA, oldB })
	return c
}

func upd(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

// loaded builds a model that holds the given sessions.
func loaded(motion bool, sessions ...Session) Model {
	m := New(newFake(), WithMotion(motion))
	m, _ = upd(m, loadedMsg{projects: newFake().projects, sessions: sessions})
	return m
}

var (
	running = Session{Name: "run", Repo: "/p/run", Status: "running"}
	exited  = Session{Name: "old", Repo: "/p/old", Status: "exited"}
	waiting = Session{Name: "ask", Repo: "/p/ask", Status: "waiting"}
	lost    = Session{Name: "gone", Repo: "/p/gone", Status: "window-lost"}
)

func tickN(m Model, n int) Model {
	for i := 0; i < n; i++ {
		m, _ = upd(m, animMsg{})
	}
	return m
}

func TestReq004NekoKeepsItsWidthOnEveryLanePosition(t *testing.T) {
	cond := runewidth.NewCondition()
	cond.EastAsianWidth = false
	if len(neko.poses) != trotSpan+1 {
		t.Fatalf("lane has %d frames, want %d", len(neko.poses), trotSpan+1)
	}
	want := cond.StringWidth(neko.poses[0].face)
	for i, p := range neko.poses {
		if got := cond.StringWidth(p.face); got != want {
			t.Errorf("position %d: width %d, want %d", i, got, want)
		}
	}
}

func TestReq004TheLibrariesAgreeOnEveryFrame(t *testing.T) {
	cond := runewidth.NewCondition()
	cond.EastAsianWidth = false
	for i, c := range cast() {
		for j, p := range allPoses(c) {
			if f := p.face; cond.StringWidth(f) != widthOf(f) {
				t.Errorf("character %d frame %d %q: runewidth and lipgloss disagree", i, j, f)
			}
		}
	}
}

func TestReq001StatusPicksTheCharacter(t *testing.T) {
	m := loaded(false, running, waiting, exited, lost)
	view := m.text()
	for _, want := range []string{"(｡•ᴗ•｡)", "(－ω－) z", "(-_-)", "(×﹏×) ✦ ✧"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}
	for _, s := range []string{"unknown"} {
		if sessionCharacter(s).poses[0].face != mochiDizzy.poses[0].face {
			t.Errorf("status %q must show dizzy Mochi", s)
		}
	}
}

func TestReq001NoSessionShowsNoCharacter(t *testing.T) {
	view := loaded(true).text()
	for _, c := range []character{mochiHappy, mochiSleep, mochiDizzy, byeWave} {
		if strings.Contains(view, strings.TrimSpace(c.poses[0].face)) {
			t.Errorf("view shows %q with no session:\n%s", c.poses[0].face, view)
		}
	}
}

// faceSet collects the faces that a model shows over n ticks.
func faceSet(m Model, n int, faces ...string) map[string]bool {
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		for _, f := range faces {
			if strings.Contains(m.text(), f) {
				seen[f] = true
			}
		}
		m = tickN(m, 1)
	}
	return seen
}

func TestReq002SleepyMochiCyclesItsZs(t *testing.T) {
	spyTimers(t)
	m := loaded(true, waiting)
	want := []string{"(－ω－) z ", "(－ω－) zZ", "(－ω－) zZz"}
	seen := faceSet(m, 24, want...)
	for _, f := range want {
		if !seen[f] {
			t.Errorf("sleepy Mochi never showed %q in 24 ticks", f)
		}
	}
}

func TestReq002DizzyMochiTwinklesItsSparks(t *testing.T) {
	spyTimers(t)
	m := loaded(true, lost)
	want := []string{"(×﹏×) ✦ ✧", "(×﹏×) ✧ ✦", "(@﹏@) ✦ ✧"}
	seen := faceSet(m, 24, want...)
	for _, f := range want {
		if !seen[f] {
			t.Errorf("dizzy Mochi never showed %q in 24 ticks", f)
		}
	}
}

func TestReq002HappyMochiPlaysAnActionOnEachBlink(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	if !strings.Contains(m.text(), "(｡•ᴗ•｡)") {
		t.Fatalf("open eyes missing:\n%s", m.text())
	}
	m, _ = upd(m, blinkMsg{})
	if m.burst != burstTicks {
		t.Fatalf("burst = %d, want %d", m.burst, burstTicks)
	}
	var seen []string
	for i := 0; i < burstTicks; i++ {
		seen = append(seen, faceOfRow(m.text(), "run"))
		m = tickN(m, 1)
	}
	if !isActionRun(mochiHappy, seen) {
		t.Fatalf("faces %q are not one idle action of happy Mochi", seen)
	}
	if m.burst != 0 || faceOfRow(m.text(), "run") != strings.TrimSpace(mochiHappy.poses[0].face) {
		t.Fatalf("the burst must end on the resting face: burst %d, face %q", m.burst, faceOfRow(m.text(), "run"))
	}
}

// faceOfRow returns the trimmed face that precedes a session name in the view.
func faceOfRow(view, name string) string {
	for _, l := range strings.Split(view, "\n") {
		if i := strings.Index(l, " "+name+"  "); i >= 0 {
			l = l[:i]
			if j := strings.LastIndex(l, "│"); j >= 0 {
				l = l[j+len("│"):]
			}
			return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), ">"))
		}
	}
	return ""
}

// isActionRun reports whether the faces hold one idle action of c, possibly
// delayed one tick, after trimming.
func isActionRun(c character, faces []string) bool {
	for _, a := range c.actions {
		for delay := 0; delay <= 1; delay++ {
			ok := true
			for i, f := range faces {
				want := strings.TrimSpace(c.poses[0].face)
				if j := i - delay; j >= 0 && j < len(a) {
					want = strings.TrimSpace(a[j].face)
				}
				if f != want {
					ok = false
					break
				}
			}
			if ok {
				return true
			}
		}
	}
	return false
}

func TestReq002NekoTrotsWhileAProjectOpens(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	if strings.Contains(m.text(), "ฅ") {
		t.Fatal("Neko shows before an open")
	}
	m, _ = upd(m, keyOf("o"))
	for i := 0; i < 3; i++ {
		want := strings.Repeat(" ", i) + "ฅ^•ﻌ•^ฅ" + strings.Repeat(" ", trotSpan-i)
		if !strings.Contains(m.text(), "  "+want) {
			t.Errorf("tick %d: view lacks the cat at column %d:\n%s", i, i, m.text())
		}
		m = tickN(m, 1)
	}
	m, _ = upd(m, resultMsg{text: "opened alpha"})
	if strings.Contains(m.text(), "ฅ") {
		t.Fatal("Neko must leave when the result arrives")
	}
}

// faceList lists the faces of a character in loop order.
func faceList(c character) []string {
	out := make([]string, len(c.poses))
	for i, p := range c.poses {
		out[i] = p.face
	}
	return out
}

func TestReq002HamuStoresAndReleases(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	m, _ = upd(m, keyOf("s"))
	for i, want := range faceList(hamuStore) {
		if !strings.Contains(m.text(), want) {
			t.Errorf("store tick %d: view lacks %q:\n%s", i, want, m.text())
		}
		m = tickN(m, 1)
	}
	m, _ = upd(m, resultMsg{text: "snapshot done"})
	if strings.Contains(m.text(), "(っ") {
		t.Fatal("Hamu must leave when the result arrives")
	}
	m, _ = upd(m, keyOf("R"))
	for i, want := range faceList(hamuFree) {
		if !strings.Contains(m.text(), want) {
			t.Errorf("restore tick %d: view lacks %q:\n%s", i, want, m.text())
		}
		m = tickN(m, 1)
	}
}

func TestReq002ByeWaveWavesOnceThenFades(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	m, _ = upd(m, resultMsg{text: "closed run", closed: "run"})
	for i, want := range faceList(byeWave) {
		if !strings.Contains(m.text(), want) {
			t.Errorf("tick %d: view lacks %q:\n%s", i, want, m.text())
		}
		m = tickN(m, 1)
	}
	if len(m.waves) != 0 {
		t.Fatalf("waves left after the fade: %v", m.waves)
	}
}

func TestReq002GhostRowKeepsTheWaveWhenTheSessionLeavesTheList(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	m, _ = upd(m, resultMsg{text: "closed run", closed: "run"})
	m, _ = upd(m, sessionsMsg{})
	view := m.text()
	if !strings.Contains(view, "run  closed") || !strings.Contains(view, "(｡•ᴗ•｡)ﾉ ") {
		t.Fatalf("ghost row missing:\n%s", view)
	}
	m = tickN(m, waveTicks)
	if strings.Contains(m.text(), "run  closed") {
		t.Fatal("ghost row must go after the wave")
	}
}

func TestReq002AFailedActionClearsItsCharacter(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	m, _ = upd(m, keyOf("o"))
	m, _ = upd(m, resultMsg{err: errBoom})
	if m.opening != "" || len(m.waves) != 0 {
		t.Fatalf("state left behind: opening %q, waves %v", m.opening, m.waves)
	}
	m, _ = upd(m, keyOf("c"))
	m, _ = upd(m, keyOf("c"))
	m, _ = upd(m, resultMsg{err: errBoom, closed: "run"})
	if len(m.waves) != 0 {
		t.Fatal("a failed close must not wave")
	}
}

func TestReq002OnlyTheBlinkTimerRunsForARestingRunningSession(t *testing.T) {
	c := spyTimers(t)
	m := loaded(true, running)
	if c.blink != 1 || c.anim != 0 {
		t.Fatalf("after load: blink %d, anim %d, want 1 and 0", c.blink, c.anim)
	}
	m, _ = upd(m, sessionsMsg{sessions: []Session{running}})
	if c.blink != 1 {
		t.Fatalf("a second blink timer started: %d", c.blink)
	}
	m, _ = upd(m, blinkMsg{})
	if c.anim != 1 || c.blink != 2 {
		t.Fatalf("after a blink: anim %d, blink %d, want 1 and 2", c.anim, c.blink)
	}
	m = tickN(m, burstTicks)
	if m.animating() {
		t.Fatal("the model still animates after the burst")
	}
	if c.anim != burstTicks {
		t.Fatalf("anim timers %d, want %d, one for each tick of the burst", c.anim, burstTicks)
	}
}

func TestReq002TheAnimationTimerStopsAfterTheLastWaveTick(t *testing.T) {
	c := spyTimers(t)
	m := loaded(true)
	m, _ = upd(m, resultMsg{closed: "run", text: "closed run"})
	if c.anim != 0 {
		t.Fatalf("a wave of an unknown session started a timer: %d", c.anim)
	}
	m.sessions = []Session{running}
	m, _ = upd(m, resultMsg{closed: "run", text: "closed run"})
	if c.anim != 1 {
		t.Fatalf("the wave must start one timer: %d", c.anim)
	}
	for i := 0; i < waveTicks; i++ {
		m, _ = upd(m, animMsg{})
	}
	if c.anim != waveTicks {
		t.Fatalf("anim timers %d, want %d, one for each of the first ticks", c.anim, waveTicks)
	}
	if len(m.waves) != 0 {
		t.Fatal("waves must end")
	}
}

func TestReq002NoIdleTimerWithNothingToShow(t *testing.T) {
	c := spyTimers(t)
	m := loaded(true)
	m, _ = upd(m, sessionsMsg{})
	if c.anim != 0 || c.blink != 0 {
		t.Fatalf("idle model scheduled timers: anim %d, blink %d", c.anim, c.blink)
	}
	_ = m
}

func TestReq002QuittingStartsNoTimer(t *testing.T) {
	c := spyTimers(t)
	m := loaded(true, exited)
	before := c.anim
	m, _ = upd(m, keyOf("q"))
	_, _ = upd(m, animMsg{})
	if c.anim != before {
		t.Fatalf("a timer started while quitting: %d to %d", before, c.anim)
	}
}

func TestReq003MotionOffSchedulesNoTimer(t *testing.T) {
	c := spyTimers(t)
	m := loaded(false, running, exited, lost)
	for _, k := range []string{"o", "s", "R", "c", "c"} {
		m, _ = upd(m, keyOf(k))
	}
	m, _ = upd(m, resultMsg{text: "closed run", closed: "run"})
	_, _ = upd(m, blinkMsg{})
	if c.anim != 0 || c.blink != 0 {
		t.Fatalf("motion off scheduled timers: anim %d, blink %d", c.anim, c.blink)
	}
}

func TestReq003MotionOffShowsStaticFaces(t *testing.T) {
	spyTimers(t)
	m := loaded(false, running, waiting, exited, lost)
	before := m.text()
	m, _ = upd(m, animMsg{})
	m, _ = upd(m, animMsg{})
	m, _ = upd(m, blinkMsg{})
	if m.text() != before {
		t.Fatalf("faces moved with motion off:\n%s\nthen\n%s", before, m.text())
	}
	for _, want := range []string{"(｡•ᴗ•｡)", "(－ω－) z", "(-_-)", "(×﹏×) ✦ ✧"} {
		if !strings.Contains(before, want) {
			t.Errorf("static view lacks %q", want)
		}
	}
	m, _ = upd(m, resultMsg{text: "closed run", closed: "run"})
	if len(m.waves) != 0 {
		t.Fatal("motion off must not wave")
	}
}

func TestReq003NewHasMotionOffByDefault(t *testing.T) {
	if New(newFake()).motion {
		t.Fatal("New must leave motion off unless WithMotion turns it on")
	}
}

func widthOf(s string) int { return lipgloss.Width(s) }

func TestReq003EveryPiyoFrameHasOneWidth(t *testing.T) {
	cond := runewidth.NewCondition()
	cond.EastAsianWidth = false
	for _, c := range []character{piyoEgg, piyoChick} {
		want := cond.StringWidth(c.poses[0].face)
		for j, p := range c.poses {
			if f := p.face; cond.StringWidth(f) != want {
				got := cond.StringWidth(f)
				t.Errorf("frame %d %q: width %d, want %d", j, f, got, want)
			}
		}
	}
	if piyoEgg.poses[0].face != "( ◯ )" || strings.TrimSpace(piyoChick.poses[0].face) != "( •ө• )" {
		t.Errorf("first frames = %q and %q", piyoEgg.poses[0].face, piyoChick.poses[0].face)
	}
}

func TestReq002WaitingShowsSleepyMochiAndExitedShowsAnotherFace(t *testing.T) {
	if sessionCharacter("waiting").poses[0].face != mochiSleep.poses[0].face {
		t.Error("a waiting session must show sleepy Mochi")
	}
	if sessionCharacter("exited").poses[0].face == mochiSleep.poses[0].face {
		t.Error("an exited session must not show sleepy Mochi")
	}
	view := loaded(true, waiting, exited).text()
	if !strings.Contains(view, "(－ω－) z") || !strings.Contains(view, "(-_-)") {
		t.Errorf("view:\n%s", view)
	}
}

func TestReq002AnExitedFaceNeedsNoAnimationTimer(t *testing.T) {
	c := spyTimers(t)
	loaded(true, exited)
	if c.anim != 0 {
		t.Errorf("a still face started %d animation timers", c.anim)
	}
}
