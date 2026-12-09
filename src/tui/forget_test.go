package tui

import (
	"slices"
	"strings"
	"testing"
)

func TestReq003XTwiceRemovesAnExitedSession(t *testing.T) {
	f := sessionsWith("exited")
	m := press(sizedAt(t, f, 100), "tab", "x")
	if !strings.Contains(m.status, "remove alpha?") || !strings.Contains(m.status, "press x again") {
		t.Fatalf("status = %q", m.status)
	}
	if slices.Contains(f.calls, "forget alpha") {
		t.Fatal("the first press removed the session")
	}
	m = press(m, "x")
	if f.count("forget alpha") != 1 {
		t.Fatalf("calls = %v", f.calls)
	}
	if m.status != "removed alpha" {
		t.Errorf("status = %q", m.status)
	}
}

func TestReq003AnotherKeyCancelsTheRemoval(t *testing.T) {
	f := sessionsWith("exited")
	m := press(sizedAt(t, f, 100), "tab", "x", "down")
	if f.count("forget alpha") != 0 || m.status != "remove cancelled" {
		t.Fatalf("calls = %v, status = %q", f.calls, m.status)
	}
}

func TestReq003XOnALiveSessionRemovesNothing(t *testing.T) {
	for _, status := range []string{"running", "waiting", "window-lost", "unknown"} {
		f := sessionsWith(status)
		m := press(sizedAt(t, f, 100), "tab", "x", "x")
		for _, c := range f.calls {
			if strings.HasPrefix(c, "forget") {
				t.Errorf("%s: unexpected call %q", status, c)
			}
		}
		if !strings.Contains(m.status, "alpha is "+status) || !strings.Contains(m.status, "Only an exited session") {
			t.Errorf("%s: status = %q", status, m.status)
		}
	}
}

func TestReq003XInTheProjectsPaneDoesNothing(t *testing.T) {
	f := sessionsWith("exited")
	m := press(sizedAt(t, f, 100), "x", "x")
	if f.count("forget alpha") != 0 || m.confirmForget != "" {
		t.Fatalf("calls = %v, confirm = %q", f.calls, m.confirmForget)
	}
}

func TestReq003XWithNoSessionSaysSo(t *testing.T) {
	f := newFake()
	f.sessions = nil
	m := press(sizedAt(t, f, 100), "tab", "x")
	if m.status != "no session to remove" {
		t.Errorf("status = %q", m.status)
	}
}

func TestReq003HelpListsX(t *testing.T) {
	m := press(sizedAt(t, newFake(), 100), "?")
	if !strings.Contains(m.text(), "x") || !strings.Contains(m.text(), "clear") {
		t.Errorf("help lacks the x key:\n%s", m.text())
	}
}

func TestReq003TheDropRunsOnceAtTheFirstLoad(t *testing.T) {
	f := newFake()
	m := started(t, f)
	for range 2 {
		next, cmd := m.Update(tickMsg{})
		m = run(next.(Model), cmd)
	}
	if f.count("drop-old") != 1 {
		t.Fatalf("calls = %v", f.calls)
	}
	first := slices.Index(f.calls, "drop-old")
	if first > slices.Index(f.calls, "sessions") {
		t.Errorf("the drop ran after the first load: %v", f.calls)
	}
}
