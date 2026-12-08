package registry

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

type fakeStates struct {
	byID map[string]string
	err  error
}

func (f fakeStates) States() (map[string]string, error) { return f.byID, f.err }

func reconcileWaiting(t *testing.T, states SessionStateReader) Status {
	t.Helper()
	wl := fakeWindows{ws: []Window{{ID: "1", Title: "run", TTY: "/dev/ttys001"}}}
	procs := fakeProcs{byTTY: map[string][]string{"/dev/ttys001": {"claude --session-id sid-1"}}}
	r, _ := newReg(t, WithWindowLister(wl), WithProcessLister(procs), WithSessionStates(states))
	if err := r.Add(Entry{Name: "run", TTY: "/dev/ttys001", SessionID: "sid-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	return statusOf(t, r, "run")
}

func TestReq002WaitingVerdict(t *testing.T) {
	if got := reconcileWaiting(t, fakeStates{byID: map[string]string{"sid-1": "waiting"}}); got != StatusWaiting {
		t.Fatalf("status = %q, want waiting", got)
	}
}

func TestReq002FallbackToRunning(t *testing.T) {
	cases := map[string]SessionStateReader{
		"busy":       fakeStates{byID: map[string]string{"sid-1": "busy"}},
		"other id":   fakeStates{byID: map[string]string{"sid-9": "waiting"}},
		"read error": fakeStates{err: errors.New("no dir")},
		"no reader":  nil,
	}
	for name, states := range cases {
		if got := reconcileWaiting(t, states); got != StatusRunning {
			t.Errorf("%s: status = %q, want running", name, got)
		}
	}
}

func TestReq002WaitingNeedsLiveWindow(t *testing.T) {
	wl := fakeWindows{}
	procs := fakeProcs{byTTY: map[string][]string{"/dev/ttys001": {"claude --session-id sid-1"}}}
	r, _ := newReg(t, WithWindowLister(wl), WithProcessLister(procs),
		WithSessionStates(fakeStates{byID: map[string]string{"sid-1": "waiting"}}))
	if err := r.Add(Entry{Name: "run", TTY: "/dev/ttys001", SessionID: "sid-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, r, "run"); got != StatusWindowLost {
		t.Fatalf("status = %q, want window-lost", got)
	}
}

func TestReq003LiveStatuses(t *testing.T) {
	for s, want := range map[Status]bool{
		StatusRunning: true, StatusWaiting: true, StatusWindowLost: false, StatusExited: false, StatusUnknown: false,
	} {
		if s.Live() != want {
			t.Errorf("%s.Live() = %v, want %v", s, s.Live(), want)
		}
	}
}

func TestReq002FileReaderDecodesTwoFields(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("1.json", `{"sessionId":"a","status":"waiting","peerToken":"secret","waitingFor":"approval"}`)
	write("2.json", `{"sessionId":"b","status":"busy"}`)
	write("3.json", `not json`)
	write("4.json", `{"status":"waiting"}`)
	write("note.txt", `{"sessionId":"c","status":"waiting"}`)
	got, err := fileStates{dir: dir}.States()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["a"] != "waiting" || got["b"] != "busy" {
		t.Fatalf("got %v", got)
	}
	if _, err := (fileStates{dir: filepath.Join(dir, "none")}).States(); err != nil {
		t.Fatalf("a missing folder is not an error, got %v", err)
	}
}

func TestReq001ReusedTTYMatchesBySessionID(t *testing.T) {
	wl := fakeWindows{ws: []Window{{ID: "1", Title: "b", TTY: "/dev/ttys004"}}}
	procs := fakeProcs{byTTY: map[string][]string{
		"/dev/ttys004": {"-zsh", "claude --session-id b --name b"},
	}}
	r, _ := newReg(t, WithWindowLister(wl), WithProcessLister(procs))
	for _, e := range []Entry{
		{Name: "stale", SessionID: "a", TTY: "/dev/ttys004"},
		{Name: "live", SessionID: "b", TTY: "/dev/ttys004"},
		{Name: "noid", TTY: "/dev/ttys004"},
	} {
		if err := r.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.Reconcile(); err != nil {
		t.Fatal(err)
	}
	want := map[string]Status{"stale": StatusExited, "live": StatusRunning, "noid": StatusRunning}
	for name, st := range want {
		if got := statusOf(t, r, name); got != st {
			t.Errorf("%s: got %s, want %s", name, got, st)
		}
	}
}

func TestReq001NamesSessionForms(t *testing.T) {
	cases := []struct {
		cmd  string
		want bool
	}{
		{"claude --session-id abc --name x", true},
		{"claude --session-id=abc", true},
		{"claude --resume abc", true},
		{"claude --resume=abc", true},
		{"claude -r abc", true},
		{"claude --session-id abcd", false},
		{"claude --name abc", false},
		{"-zsh abc", false},
		{"node /opt/claude-code/cli.js --resume abc", true},
		{"node server.js --resume abc", false},
		{"", false},
		{"/usr/local/bin/claude --resume abc", true},
	}
	for _, c := range cases {
		if got := namesSession(c.cmd, "abc"); got != c.want {
			t.Errorf("%q: got %v, want %v", c.cmd, got, c.want)
		}
	}
}
