package registry

import (
	"errors"
	"testing"
	"time"
)

// REQ-001 (feature 0000121-reopen-sessions-after-a-restart): Reconcile marks
// the sessions that the last boot ended.

// restartBoot is the fake boot time that the restart tests use.
var restartBoot = time.Date(2026, 12, 6, 5, 46, 40, 0, time.UTC)

// fakeBoot reports a fixed boot time, or an error, and counts the reads.
type fakeBoot struct {
	at    time.Time
	err   error
	reads *int
}

func (f fakeBoot) BootTime() (time.Time, error) {
	if f.reads != nil {
		*f.reads++
	}
	return f.at, f.err
}

// restartReg opens a registry whose clock reads *now.
func restartReg(t *testing.T, now *time.Time, opts ...Option) (*Registry, string) {
	t.Helper()
	return newReg(t, append([]Option{WithClock(func() time.Time { return *now })}, opts...)...)
}

// restartFlag reports the endedAtRestart flag of the entry called name.
func restartFlag(t *testing.T, r *Registry, name string) bool {
	t.Helper()
	got, err := r.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range got {
		if e.Name == name {
			return e.EndedAtRestart
		}
	}
	t.Fatalf("no entry %q", name)
	return false
}

func TestReq001RestartOnlyOlderSessionIsFlagged(t *testing.T) {
	now := restartBoot.Add(-time.Hour)
	r, _ := restartReg(t, &now,
		WithWindowLister(fakeWindows{}), WithProcessLister(fakeProcs{}),
		WithBootTime(fakeBoot{at: restartBoot}))
	if err := r.Add(Entry{Name: "older", TTY: "/dev/ttys001", Status: StatusRunning}); err != nil {
		t.Fatal(err)
	}
	now = restartBoot.Add(time.Hour)
	if err := r.Add(Entry{Name: "newer", TTY: "/dev/ttys002", Status: StatusRunning}); err != nil {
		t.Fatal(err)
	}
	now = restartBoot.Add(2 * time.Hour)
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"older", "newer"} {
		if got := statusOf(t, r, name); got != StatusExited {
			t.Fatalf("%s: got status %s, want exited", name, got)
		}
	}
	if !restartFlag(t, r, "older") {
		t.Error("older: no endedAtRestart flag")
	}
	if restartFlag(t, r, "newer") {
		t.Error("newer: endedAtRestart flag set")
	}
}

func TestReq001RestartMarksWaitingAndWindowLostOnly(t *testing.T) {
	now := restartBoot.Add(-time.Hour)
	r, _ := restartReg(t, &now,
		WithWindowLister(fakeWindows{}), WithProcessLister(fakeProcs{}),
		WithBootTime(fakeBoot{at: restartBoot}))
	for _, e := range []Entry{
		{Name: "waiting", TTY: "/dev/ttys001", Status: StatusWaiting},
		{Name: "lost", TTY: "/dev/ttys002", Status: StatusWindowLost},
		{Name: "unknown", TTY: "/dev/ttys003", Status: StatusUnknown},
		{Name: "exited", TTY: "/dev/ttys004", Status: StatusExited},
	} {
		if err := r.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	now = restartBoot.Add(2 * time.Hour)
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"waiting": true, "lost": true, "unknown": false, "exited": false}
	for name, flagged := range want {
		if got := restartFlag(t, r, name); got != flagged {
			t.Errorf("%s: got endedAtRestart %v, want %v", name, got, flagged)
		}
	}
}

func TestReq001RestartFailedBootReadMarksNothing(t *testing.T) {
	now := restartBoot.Add(-time.Hour)
	r, _ := restartReg(t, &now,
		WithWindowLister(fakeWindows{}), WithProcessLister(fakeProcs{}),
		WithBootTime(fakeBoot{err: errors.New("sysctl failed")}))
	if err := r.Add(Entry{Name: "a1", TTY: "/dev/ttys001", Status: StatusRunning}); err != nil {
		t.Fatal(err)
	}
	now = restartBoot.Add(time.Hour)
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, r, "a1"); got != StatusExited {
		t.Fatalf("got status %s, want exited", got)
	}
	if restartFlag(t, r, "a1") {
		t.Error("a1: endedAtRestart flag set after a failed boot read")
	}
}

func TestReq001RestartLiveAgainClearsFlag(t *testing.T) {
	now := restartBoot.Add(-time.Hour)
	r, dir := restartReg(t, &now,
		WithWindowLister(fakeWindows{}), WithProcessLister(fakeProcs{}),
		WithBootTime(fakeBoot{at: restartBoot}))
	if err := r.Add(Entry{Name: "a1", WindowID: "w1", SessionID: "sid-a1", TTY: "/dev/ttys001", Status: StatusRunning}); err != nil {
		t.Fatal(err)
	}
	now = restartBoot.Add(time.Hour)
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if !restartFlag(t, r, "a1") {
		t.Fatal("setup: a1 has no endedAtRestart flag after the first Reconcile")
	}
	// The window and the claude process come back.
	back := Open(dir,
		WithClock(func() time.Time { return now }),
		WithWindowLister(fakeWindows{ws: []Window{{ID: "w1", Title: "a1", TTY: "/dev/ttys001"}}}),
		WithProcessLister(fakeProcs{byTTY: map[string][]string{"/dev/ttys001": {"claude --session-id sid-a1"}}}),
		WithBootTime(fakeBoot{at: restartBoot}))
	if _, err := back.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, back, "a1"); got != StatusRunning {
		t.Fatalf("got status %s, want running", got)
	}
	if restartFlag(t, back, "a1") {
		t.Error("a1: endedAtRestart flag kept after the session turned running again")
	}
}

func TestReq001RestartNoBootReadWithoutExit(t *testing.T) {
	reads := 0
	now := restartBoot.Add(-time.Hour)
	r, _ := restartReg(t, &now,
		WithWindowLister(fakeWindows{ws: []Window{{ID: "w1", TTY: "/dev/ttys001"}}}),
		WithProcessLister(fakeProcs{byTTY: map[string][]string{"/dev/ttys001": {"claude --session-id sid-a1"}}}),
		WithBootTime(fakeBoot{at: restartBoot, reads: &reads}))
	if err := r.Add(Entry{Name: "a1", WindowID: "w1", SessionID: "sid-a1", TTY: "/dev/ttys001", Status: StatusRunning}); err != nil {
		t.Fatal(err)
	}
	now = restartBoot.Add(time.Hour)
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, r, "a1"); got != StatusRunning {
		t.Fatalf("setup: got status %s, want running", got)
	}
	if reads != 0 {
		t.Errorf("boot time read %d times with no entry exited, want 0", reads)
	}
}

func TestReq001RestartUpdateToExitedIsNotFlagged(t *testing.T) {
	now := restartBoot.Add(-time.Hour)
	r, _ := restartReg(t, &now, WithBootTime(fakeBoot{at: restartBoot}))
	if err := r.Add(Entry{Name: "a1", TTY: "/dev/ttys001", Status: StatusRunning}); err != nil {
		t.Fatal(err)
	}
	now = restartBoot.Add(time.Hour)
	if err := r.Update("a1", func(e *Entry) { e.Status = StatusExited }); err != nil {
		t.Fatal(err)
	}
	if restartFlag(t, r, "a1") {
		t.Error("a1: endedAtRestart flag set by Update")
	}
}

func TestReq001RestartParseBootTimeGood(t *testing.T) {
	got, err := parseBootTime("{ sec = 1765000000, usec = 123456 } Sat Dec  6 05:46:40 2025\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Unix(1765000000, 123456000); !got.Equal(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestReq001RestartParseBootTimeBad(t *testing.T) {
	for _, in := range []string{
		"",
		"Sat Dec  6 05:46:40 2025",
		"{ sec = x, usec = 1 } Sat Dec  6 05:46:40 2025",
		"{ usec = 123456 } Sat Dec  6 05:46:40 2025",
	} {
		if got, err := parseBootTime(in); err == nil {
			t.Errorf("%q: got %v, want an error", in, got)
		}
	}
}
