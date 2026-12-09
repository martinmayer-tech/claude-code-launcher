package tui

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func sessionsWith(status string) *fakeBackend {
	f := newFake()
	f.sessions = []Session{{Name: "alpha", Repo: "/p/alpha", Status: status}}
	return f
}

func TestReq003EnterFocusesALiveSession(t *testing.T) {
	for _, status := range []string{"running", "waiting"} {
		f := sessionsWith(status)
		m := press(sizedAt(t, f, 100), "tab")
		f.calls = nil
		m = press(m, "enter")
		if !slices.Contains(f.calls, "focus alpha") {
			t.Errorf("%s: calls = %v, want focus alpha", status, f.calls)
		}
		if slices.Contains(f.calls, "open alpha") {
			t.Errorf("%s: enter opened a session: %v", status, f.calls)
		}
		if !strings.Contains(m.status, "Brought session alpha") {
			t.Errorf("%s: status = %q", status, m.status)
		}
	}
}

func TestReq003EnterOnAnEndedSessionExplainsR(t *testing.T) {
	f := sessionsWith("exited")
	m := press(sizedAt(t, f, 100), "tab")
	f.calls = nil
	m = press(m, "enter")
	for _, c := range f.calls {
		if strings.HasPrefix(c, "focus") || strings.HasPrefix(c, "open") {
			t.Errorf("unexpected call %q", c)
		}
	}
	if !strings.Contains(m.status, "alpha") || !strings.Contains(m.status, "r") {
		t.Errorf("status = %q", m.status)
	}
	if !strings.Contains(m.status, "Press r") {
		t.Errorf("status lacks the r key: %q", m.status)
	}
}

func TestReq003OAndProjectEnterStillOpen(t *testing.T) {
	f := newFake()
	m := sizedAt(t, f, 100)
	press(m, "enter")
	if !slices.Contains(f.calls, "open alpha") {
		t.Errorf("projects pane enter: calls = %v", f.calls)
	}
	f = newFake()
	m = press(sizedAt(t, f, 100), "tab")
	f.calls = nil
	press(m, "o")
	if !slices.Contains(f.calls, "open alpha") {
		t.Errorf("sessions pane o: calls = %v", f.calls)
	}
}

func TestReq003EnterWithNoSessionSaysSo(t *testing.T) {
	f := newFake()
	f.sessions = nil
	m := press(sizedAt(t, f, 100), "tab")
	f.calls = nil
	m = press(m, "enter")
	if m.status != "no session selected" {
		t.Errorf("status = %q", m.status)
	}
	if len(f.calls) != 0 {
		t.Errorf("calls = %v", f.calls)
	}
}

func TestReq003AFocusErrorShowsInTheStatusLine(t *testing.T) {
	f := sessionsWith("running")
	f.focusErr = errors.New("window is gone")
	m := press(sizedAt(t, f, 100), "tab", "enter")
	if !strings.Contains(m.status, "window is gone") {
		t.Errorf("status = %q", m.status)
	}
}

func TestReq003TheSessionFooterListsEnterAsFocus(t *testing.T) {
	m := press(sizedAt(t, sessionsWith("running"), 100), "tab")
	if foot := m.footerText(); !strings.Contains(foot, "focus") {
		t.Errorf("session footer lacks focus: %s", foot)
	}
}
