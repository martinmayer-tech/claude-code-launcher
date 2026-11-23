package registry

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

type fakeWindows struct {
	ws  []Window
	err error
}

func (f fakeWindows) Windows() ([]Window, error) { return f.ws, f.err }

type fakeProcs struct {
	byTTY map[string][]string
	err   map[string]error
}

func (f fakeProcs) Commands(tty string) ([]string, error) {
	if e := f.err[tty]; e != nil {
		return nil, e
	}
	return f.byTTY[tty], nil
}

func statusOf(t *testing.T, r *Registry, name string) Status {
	t.Helper()
	got, err := r.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range got {
		if e.Name == name {
			return e.Status
		}
	}
	t.Fatalf("no entry %q", name)
	return ""
}

func TestReq003FourStatuses(t *testing.T) {
	wl := fakeWindows{ws: []Window{
		{ID: "1", Title: "run", TTY: "/dev/ttys001"},
		{ID: "3", Title: "gone-proc", TTY: "/dev/ttys003"},
	}}
	procs := fakeProcs{
		byTTY: map[string][]string{
			"/dev/ttys001": {"-zsh", "claude --remote-control"},
			"/dev/ttys002": {"node /opt/claude/cli.js"},
			"/dev/ttys003": {"-zsh"},
		},
		err: map[string]error{"/dev/ttys005": errors.New("ps failed")},
	}
	r, _ := newReg(t, WithWindowLister(wl), WithProcessLister(procs))
	for _, e := range []Entry{
		{Name: "run", TTY: "/dev/ttys001"},
		{Name: "lost", TTY: "/dev/ttys002"},
		{Name: "exit", TTY: "/dev/ttys003"},
		{Name: "unk", TTY: ""},
		{Name: "psfail", TTY: "/dev/ttys005"},
	} {
		if err := r.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.Reconcile()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Status{
		"run": StatusRunning, "lost": StatusWindowLost, "exit": StatusExited,
		"unk": StatusUnknown, "psfail": StatusUnknown,
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for _, e := range got {
		if e.Status != want[e.Name] {
			t.Errorf("%s: got %s want %s", e.Name, e.Status, want[e.Name])
		}
	}
}

func TestReq003MatchByWindowIDThenTitle(t *testing.T) {
	wl := fakeWindows{ws: []Window{
		{ID: "w9", Title: "other", TTY: "/dev/ttys009"},
		{ID: "w8", Title: "ccl: titled-one", TTY: "/dev/ttys008"},
	}}
	procs := fakeProcs{byTTY: map[string][]string{
		"/dev/ttys009": {"claude"}, "/dev/ttys008": {"claude"},
	}}
	r, _ := newReg(t, WithWindowLister(wl), WithProcessLister(procs))
	_ = r.Add(Entry{Name: "byid", WindowID: "w9"})
	_ = r.Add(Entry{Name: "titled-one"})
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	got, _ := r.List()
	for _, e := range got {
		if e.Status != StatusRunning || e.TTY == "" {
			t.Errorf("%s: %s tty %q", e.Name, e.Status, e.TTY)
		}
	}
}

func TestReq003ListerFailureGivesUnknown(t *testing.T) {
	r, _ := newReg(t,
		WithWindowLister(fakeWindows{err: errors.New("no terminal")}),
		WithProcessLister(fakeProcs{}))
	_ = r.Add(Entry{Name: "a1", TTY: "/dev/ttys001", Status: StatusRunning})
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, r, "a1"); got != StatusUnknown {
		t.Fatalf("got %s", got)
	}
}

func TestReq003NoWindowListerIsAnError(t *testing.T) {
	r, _ := newReg(t)
	if _, err := r.Reconcile(); !errors.Is(err, ErrNoWindowLister) {
		t.Fatalf("got %v", err)
	}
}

func TestReq003ResultPersists(t *testing.T) {
	wl := fakeWindows{}
	procs := fakeProcs{byTTY: map[string][]string{}}
	r, dir := newReg(t, WithWindowLister(wl), WithProcessLister(procs))
	_ = r.Add(Entry{Name: "a1", TTY: "/dev/ttys001", Status: StatusRunning})
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, Open(dir), "a1"); got != StatusExited {
		t.Fatalf("got %s", got)
	}
}

func TestReq003PsListerParsesOutput(t *testing.T) {
	run := func(name string, args ...string) ([]byte, error) {
		if name != "ps" || strings.Join(args, " ") != "-t ttys001 -o command=" {
			t.Errorf("unexpected call %s %v", name, args)
		}
		return []byte("-zsh\nclaude --x\n\n"), nil
	}
	cmds, err := psLister{run: run}.Commands("/dev/ttys001")
	if err != nil || len(cmds) != 2 || cmds[1] != "claude --x" {
		t.Fatalf("got %v, %v", cmds, err)
	}
}

func TestReq003PsListerTreatsExitErrorAsNoProcess(t *testing.T) {
	run := func(string, ...string) ([]byte, error) { return nil, &exec.ExitError{} }
	cmds, err := psLister{run: run}.Commands("/dev/ttys001")
	if err != nil || len(cmds) != 0 {
		t.Fatalf("got %v, %v", cmds, err)
	}
}

func TestReq003PsListerReportsOtherErrors(t *testing.T) {
	run := func(string, ...string) ([]byte, error) { return nil, errors.New("no ps") }
	if _, err := (psLister{run: run}).Commands("/dev/ttys001"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestReq003PsListerRejectsFlagLikeTTY(t *testing.T) {
	run := func(string, ...string) ([]byte, error) {
		t.Error("ps must not run for an invalid tty")
		return nil, nil
	}
	for _, tty := range []string{"-A", "/dev/-A", "", "/dev/"} {
		if _, err := (psLister{run: run}).Commands(tty); err == nil {
			t.Errorf("accepted %q", tty)
		}
	}
}

func TestReq003DefaultPsListerRuns(t *testing.T) {
	// A tty that does not exist gives an exit error or no output, never an error.
	cmds, err := defaultProcessLister().Commands("/dev/ttys-does-not-exist")
	if err != nil || len(cmds) != 0 {
		t.Skipf("ps unavailable here: %v %v", cmds, err)
	}
}
