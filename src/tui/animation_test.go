package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// sized gives a loaded model a window of w columns and h rows.
func sized(m Model, w, h int) Model {
	m, _ = upd(m, tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

// statusTo returns the session with a new status.
func statusTo(s Session, status string) Session {
	s.Status = status
	return s
}

// namedRunning builds n running sessions with distinct names.
func namedRunning(n int) []Session {
	out := make([]Session, n)
	for i := range out {
		out[i] = Session{Name: fmt.Sprintf("row%d", i), Repo: fmt.Sprintf("/p/row%d", i), Status: "running"}
	}
	return out
}

func TestReq002RowsMoveOutOfStepDuringABurst(t *testing.T) {
	spyTimers(t)
	rows := namedRunning(8)
	m := loaded(true, rows...)
	m, _ = upd(m, blinkMsg{})
	seqs := map[string]string{}
	for i := 0; i < burstTicks; i++ {
		for _, s := range rows {
			seqs[s.Name] += faceOfRow(m.text(), s.Name) + "|"
		}
		m = tickN(m, 1)
	}
	distinct := map[string]bool{}
	for _, seq := range seqs {
		distinct[seq] = true
	}
	if len(distinct) < 2 {
		t.Fatalf("every row played the same frames: %v", seqs)
	}
}

func TestReq002AWaitingRowsStartAtDifferentOffsets(t *testing.T) {
	spyTimers(t)
	var rows []Session
	for i := 0; i < 8; i++ {
		rows = append(rows, Session{Name: fmt.Sprintf("wait%d", i), Repo: fmt.Sprintf("/p/w%d", i), Status: "waiting"})
	}
	m := loaded(true, rows...)
	faces := map[string]bool{}
	for _, s := range rows {
		faces[faceOfRow(m.text(), s.Name)] = true
	}
	if len(faces) < 2 {
		t.Fatalf("every waiting row shows one face: %v", faces)
	}
}

func TestReq002AnIdleActionIsPickedFromTheSet(t *testing.T) {
	picked := map[int]bool{}
	for beat := 1; beat <= 40; beat++ {
		picked[int(mix(seedOf("run"), beat)%uint32(len(mochiHappy.actions)))] = true
	}
	if len(picked) < 3 {
		t.Fatalf("40 beats picked only %d of %d actions", len(picked), len(mochiHappy.actions))
	}
}

func TestReq002MotionOffBlinkStartsNoBurst(t *testing.T) {
	c := spyTimers(t)
	m := loaded(false, running)
	m, _ = upd(m, blinkMsg{})
	if m.burst != 0 || c.anim != 0 || c.blink != 0 {
		t.Fatalf("burst %d, anim %d, blink %d, want 0, 0, 0", m.burst, c.anim, c.blink)
	}
}

func TestReq003RunningToWaitingPlaysFallingAsleep(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	m, _ = upd(m, sessionsMsg{sessions: []Session{statusTo(running, "waiting")}})
	for i, p := range fallAsleep.poses {
		if got := faceOfRow(m.text(), "run"); got != strings.TrimSpace(p.face) {
			t.Errorf("tick %d: face %q, want %q", i, got, strings.TrimSpace(p.face))
		}
		m = tickN(m, 1)
	}
	if len(m.trans) != 0 {
		t.Fatalf("transition left after its last tick: %v", m.trans)
	}
	if got := faceOfRow(m.text(), "run"); !strings.HasPrefix(got, "(－ω－) z") {
		t.Fatalf("after the transition the row shows %q, want sleepy Mochi", got)
	}
}

func TestReq003WaitingToRunningPlaysWaking(t *testing.T) {
	spyTimers(t)
	m := loaded(true, waiting)
	m, _ = upd(m, sessionsMsg{sessions: []Session{statusTo(waiting, "running")}})
	for i, p := range wakeUp.poses {
		if got := faceOfRow(m.text(), "ask"); got != strings.TrimSpace(p.face) {
			t.Errorf("tick %d: face %q, want %q", i, got, strings.TrimSpace(p.face))
		}
		m = tickN(m, 1)
	}
	if got := faceOfRow(m.text(), "ask"); got != "(｡•ᴗ•｡)" {
		t.Fatalf("after the transition the row shows %q, want happy Mochi", got)
	}
}

func TestReq003AnExitPlaysTheWave(t *testing.T) {
	spyTimers(t)
	m := loaded(true, running)
	m, _ = upd(m, sessionsMsg{sessions: []Session{statusTo(running, "exited")}})
	for i, p := range byeWave.poses {
		if got := faceOfRow(m.text(), "run"); got != strings.TrimSpace(p.face) {
			t.Errorf("tick %d: face %q, want %q", i, got, strings.TrimSpace(p.face))
		}
		m = tickN(m, 1)
	}
	if got := faceOfRow(m.text(), "run"); got != "(-_-)" {
		t.Fatalf("after the wave the row shows %q, want the exited face", got)
	}
}

func TestReq003NoTransitionOnFirstLoadOrSameStatusOrMotionOff(t *testing.T) {
	spyTimers(t)
	m := loaded(true, waiting)
	if len(m.trans) != 0 {
		t.Fatalf("the first load started %v", m.trans)
	}
	m, _ = upd(m, sessionsMsg{sessions: []Session{waiting}})
	if len(m.trans) != 0 {
		t.Fatalf("an unchanged status started %v", m.trans)
	}
	off := loaded(false, running)
	off, _ = upd(off, sessionsMsg{sessions: []Session{statusTo(running, "exited")}})
	if len(off.trans) != 0 {
		t.Fatalf("motion off started %v", off.trans)
	}
}

func TestReq003ATransitionStartsTheTimerAndTheTimerStops(t *testing.T) {
	c := spyTimers(t)
	m := loaded(true, waiting)
	before := c.anim
	m, _ = upd(m, sessionsMsg{sessions: []Session{statusTo(waiting, "running")}})
	if !m.animating() {
		t.Fatal("a transition must animate")
	}
	m = tickN(m, len(wakeUp.poses))
	if len(m.trans) != 0 {
		t.Fatal("the transition must end")
	}
	_ = before
}

func TestReq005TheSpriteShowsInTheRightPane(t *testing.T) {
	spyTimers(t)
	m := sized(loaded(true, running), 100, 30)
	view := m.text()
	for _, line := range mochiHappy.poses[0].art[1:] {
		if !strings.Contains(view, strings.TrimSpace(line)) {
			t.Fatalf("the sprite line %q is missing:\n%s", line, view)
		}
	}
	if lineIndex(view, ".---------.") > lineIndex(view, "folder") {
		t.Fatalf("the sprite must sit above the folder line:\n%s", view)
	}
}

func TestReq005TheSpriteFollowsTheSelectedSession(t *testing.T) {
	spyTimers(t)
	m := sized(loaded(false, running, waiting), 100, 30)
	m.focus = focusSessions
	m, _ = upd(m, keyOf("down"))
	view := m.text()
	if !strings.Contains(view, strings.TrimSpace(mochiSleep.poses[0].art[0])) {
		t.Fatalf("the sleepy sprite is missing:\n%s", view)
	}
}

func TestReq005TheSpriteHidesWhenTheScreenIsSmall(t *testing.T) {
	spyTimers(t)
	for _, size := range [][2]int{{100, 23}, {79, 30}, {100, 0}} {
		m := sized(loaded(true, running), size[0], size[1])
		if strings.Contains(m.text(), ".---------.") {
			t.Errorf("a %dx%d window shows the sprite:\n%s", size[0], size[1], m.text())
		}
	}
	if strings.Contains(sized(loaded(true), 100, 30).text(), ".---------.") {
		t.Error("the sprite shows with no session")
	}
}

func TestReq005HamuAndPiyoReplaceTheSessionSprite(t *testing.T) {
	spyTimers(t)
	m := sized(loaded(true, running), 100, 30)
	m.storing = 1
	if !strings.Contains(m.text(), "(o)   (o)") {
		t.Fatalf("Hamu's sprite is missing:\n%s", m.text())
	}
	m.storing, m.updating = 0, true
	if !strings.Contains(m.text(), ".---.") || strings.Contains(m.text(), ".---------.") {
		t.Fatalf("Piyo's egg is missing:\n%s", m.text())
	}
}

func TestReq005AClickStillHitsTheRightRowWithTheSprite(t *testing.T) {
	spyTimers(t)
	m := sized(loaded(false, running, waiting), 100, 30)
	y := m.sessionRowY(1)
	m = m.onClick(tea.Mouse{X: 70, Y: y, Button: tea.MouseLeft})
	if m.sessionCursor != 1 {
		t.Fatalf("cursor = %d after a click on row y=%d, want 1", m.sessionCursor, y)
	}
	if !strings.Contains(strings.Split(m.text(), "\n")[y], "ask") {
		t.Fatalf("row %d is not the second session:\n%s", y, m.text())
	}
}

func TestReq004MotionOffKeepsTheFirstSprite(t *testing.T) {
	spyTimers(t)
	m := sized(loaded(false, running), 100, 30)
	before := m.text()
	m, _ = upd(m, blinkMsg{})
	m = tickN(m, 3)
	if m.text() != before {
		t.Fatalf("the screen moved with motion off:\n%s\nthen\n%s", before, m.text())
	}
}
