package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func movedToWaiting(t *testing.T, f *fakeBackend) Model {
	t.Helper()
	f.projects = []Project{{Name: "api", Path: "/p/api"}}
	f.sessions = []Session{{Name: "alpha", Repo: "/p/api", Status: "running"}}
	m := started(t, f)
	f.sessions = []Session{{Name: "alpha", Repo: "/p/api", Status: "waiting"}}
	return run(m, m.loadSessions())
}

func TestReq004OneChangeSendsOneNotification(t *testing.T) {
	for _, motion := range []bool{true, false} {
		noTick(t)
		oldAnim, oldBlink := scheduleAnim, scheduleBlink
		scheduleAnim = func(time.Duration) tea.Cmd { return nil }
		scheduleBlink = func(time.Duration) tea.Cmd { return nil }
		t.Cleanup(func() { scheduleAnim, scheduleBlink = oldAnim, oldBlink })
		f := newFake()
		f.projects = []Project{{Name: "api", Path: "/p/api"}}
		f.sessions = []Session{{Name: "alpha", Repo: "/p/api", Status: "running"}}
		m := New(f, WithMotion(motion))
		m = run(m, m.Init())
		f.sessions = []Session{{Name: "alpha", Repo: "/p/api", Status: "waiting"}}
		m = run(m, m.loadSessions())
		if len(f.notices) != 1 || f.notices[0] != "ccl: Session alpha in project api waits for you" {
			t.Fatalf("motion %v: notices = %q", motion, f.notices)
		}
		run(m, m.loadSessions())
		if len(f.notices) != 1 {
			t.Errorf("motion %v: a second refresh sent another: %q", motion, f.notices)
		}
	}
}

func TestReq004FirstLoadSendsNone(t *testing.T) {
	f := newFake()
	f.sessions = []Session{{Name: "alpha", Repo: "/p/alpha", Status: "waiting"}}
	started(t, f)
	if len(f.notices) != 0 {
		t.Errorf("notices = %q, want none", f.notices)
	}
}

func TestReq004SettingOffSendsNone(t *testing.T) {
	f := newFake()
	f.notifyOff = true
	movedToWaiting(t, f)
	if len(f.notices) != 0 {
		t.Errorf("notices = %q, want none", f.notices)
	}
}

func TestReq004ASessionInNoProjectNamesOnlyTheSession(t *testing.T) {
	f := newFake()
	f.projects = nil
	f.sessions = []Session{{Name: "lone", Repo: "/elsewhere", Status: "running"}}
	m := started(t, f)
	f.sessions = []Session{{Name: "lone", Repo: "/elsewhere", Status: "waiting"}}
	run(m, m.loadSessions())
	if len(f.notices) != 1 || f.notices[0] != "ccl: Session lone waits for you" {
		t.Errorf("notices = %q", f.notices)
	}
}

func TestReq004AFailureShowsInTheStatusLine(t *testing.T) {
	f := newFake()
	f.notifyErr = errors.New("osascript refused")
	m := movedToWaiting(t, f)
	if !strings.Contains(m.status, "error: ") || !strings.Contains(m.status, "osascript refused") {
		t.Errorf("status = %q", m.status)
	}
	if m.quitting {
		t.Error("the TUI must keep running")
	}
}

func TestReq004AWaitingToRunningToWaitingSendsAgain(t *testing.T) {
	f := newFake()
	m := movedToWaiting(t, f)
	f.sessions = []Session{{Name: "alpha", Repo: "/p/api", Status: "running"}}
	m = run(m, m.loadSessions())
	f.sessions = []Session{{Name: "alpha", Repo: "/p/api", Status: "waiting"}}
	run(m, m.loadSessions())
	if len(f.notices) != 2 {
		t.Errorf("notices = %q, want two", f.notices)
	}
}
