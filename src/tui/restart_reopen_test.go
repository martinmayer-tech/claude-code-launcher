package tui

import (
	"strings"
	"testing"
)

// REQ-002 (feature 0000121-reopen-sessions-after-a-restart): the TUI offers to
// reopen the sessions that a restart ended.

// ended is a session that a restart ended.
func ended(name string) Session {
	return Session{Name: name, Repo: "/p/alpha", Status: "exited", EndedAtRestart: true}
}

func TestReq002FirstLoadNamesTheEndedSessions(t *testing.T) {
	f := newFake()
	f.sessions = []Session{ended("api"), ended("web"), {Name: "other", Repo: "/p/alpha", Status: "exited"}}
	m := started(t, f)
	want := "2 sessions ended at the last restart. Press R to reopen them."
	if m.status != want || !strings.Contains(m.text(), want) {
		t.Fatalf("status %q, view:\n%s", m.status, m.text())
	}
}

func TestReq002FirstLoadNamesOneEndedSession(t *testing.T) {
	f := newFake()
	f.sessions = []Session{ended("api")}
	m := started(t, f)
	if want := "1 session ended at the last restart. Press R to reopen it."; m.status != want {
		t.Fatalf("status %q, want %q", m.status, want)
	}
}

func TestReq002ARefreshDoesNotOfferAgain(t *testing.T) {
	f := newFake()
	f.sessions = []Session{ended("api")}
	m := started(t, f)
	if !strings.Contains(m.status, "ended at the last restart") {
		t.Fatalf("status %q", m.status)
	}
	m.status = "later"
	next, _ := m.Update(sessionsMsg{sessions: f.sessions})
	if got := next.(Model).status; got != "later" {
		t.Fatalf("status %q, want later", got)
	}
}

func TestReq002ASecondRestoreKeyIsIgnoredWhileOneRuns(t *testing.T) {
	f := newFake()
	m := started(t, f)
	next, first := m.Update(keyOf("R"))
	next, second := next.(Model).Update(keyOf("R"))
	m = run(run(next.(Model), first), second)
	if n := f.count("restore"); n != 1 {
		t.Fatalf("restore ran %d times, want 1", n)
	}
	press(m, "R")
	if n := f.count("restore"); n != 2 {
		t.Fatalf("after the end, restore ran %d times, want 2", n)
	}
}
