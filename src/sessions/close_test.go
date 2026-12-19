package sessions

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// fakeClock never waits. Sleep moves Now forward, so a timeline runs at once.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time        { return c.now }
func (c *fakeClock) Sleep(d time.Duration) { c.now = c.now.Add(d) }

// fakeProcs holds the processes of each tty.
type fakeProcs struct {
	mu    sync.Mutex
	byTTY map[string][]Process
	err   error
}

func (f *fakeProcs) OnTTY(tty string) ([]Process, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Process(nil), f.byTTY[tty]...), f.err
}

// drop removes every process that names a pid.
func (f *fakeProcs) drop(pid int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for tty, list := range f.byTTY {
		var keep []Process
		for _, p := range list {
			if p.PID != pid {
				keep = append(keep, p)
			}
		}
		f.byTTY[tty] = keep
	}
}

// dropClaude removes the claude processes of one tty and keeps the rest.
func (f *fakeProcs) dropClaude(tty string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var keep []Process
	for _, p := range f.byTTY[tty] {
		if !strings.Contains(p.Command, "claude") {
			keep = append(keep, p)
		}
	}
	f.byTTY[tty] = keep
}

type signalRecord struct {
	pid int
	at  time.Time
}

// fakeSignal records each SIGTERM. A process ends unless survive is set.
type fakeSignal struct {
	procs   *fakeProcs
	clock   *fakeClock
	survive bool
	sent    []signalRecord
}

func (s *fakeSignal) Term(pid int) error {
	s.sent = append(s.sent, signalRecord{pid, s.clock.now})
	if !s.survive {
		s.procs.drop(pid)
	}
	return nil
}

type closeEnv struct {
	reg    *registry.Registry
	term   *terminal.Fake
	procs  *fakeProcs
	sig    *fakeSignal
	clock  *fakeClock
	closer *Closer
	start  time.Time
	nextID int
}

func newCloseEnv(t *testing.T) *closeEnv {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)}
	procs := &fakeProcs{byTTY: map[string][]Process{}}
	e := &closeEnv{
		reg:   registry.Open(t.TempDir()),
		term:  &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
		procs: procs,
		sig:   &fakeSignal{procs: procs, clock: clock},
		clock: clock,
		start: clock.now,
	}
	e.closer = &Closer{Terminal: e.term, Registry: e.reg, Procs: procs, Signal: e.sig, Clock: clock}
	return e
}

// session opens a fake window and records a running entry with a claude process.
func (e *closeEnv) session(t *testing.T, name string) registry.Entry {
	t.Helper()
	e.nextID++
	id := fmt.Sprintf("00000000-0000-4000-8000-%012d", e.nextID)
	w, err := e.term.Open(context.Background(), terminal.OpenRequest{Name: name, Dir: t.TempDir(), Command: "claude", Args: []string{"--session-id", id}})
	if err != nil {
		t.Fatal(err)
	}
	ent := registry.Entry{Name: name, RepoPath: "/work/" + name, SessionID: id, WindowID: w.ID, TTY: w.TTY, Status: registry.StatusRunning}
	if err := e.reg.Add(ent); err != nil {
		t.Fatal(err)
	}
	e.procs.byTTY[w.TTY] = []Process{
		{PID: 100 + e.nextID*10, Command: "login -pfl user /bin/zsh"},
		{PID: 101 + e.nextID*10, Command: "-zsh"},
		{PID: 102 + e.nextID*10, Command: "claude --session-id " + id + " --name " + name + " --remote-control " + name},
	}
	return ent
}

// exitsOnSlash makes /exit end the claude process of every window.
func (e *closeEnv) exitsOnSlash() {
	e.term.OnSend = func(w terminal.Window, text string) {
		if text == "/exit" {
			e.procs.dropClaude(w.TTY)
		}
	}
}

func (e *closeEnv) entry(t *testing.T, name string) registry.Entry {
	t.Helper()
	list, err := e.reg.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, en := range list {
		if en.Name == name {
			return en
		}
	}
	t.Fatalf("no entry %q", name)
	return registry.Entry{}
}

func TestReq002ExitSucceeds(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	e.exitsOnSlash()
	res, err := e.closer.Close(t.Context(), "api")
	if err != nil {
		t.Fatal(err)
	}
	if res.Method != MethodExit || res.SessionID != ent.SessionID {
		t.Fatalf("result %+v", res)
	}
	if sent := e.term.Sent(); len(sent) != 1 || sent[0].Text != "/exit" || sent[0].WindowID != ent.WindowID {
		t.Fatalf("sent %+v", sent)
	}
	if len(e.sig.sent) != 0 {
		t.Fatalf("signals %+v", e.sig.sent)
	}
	if len(e.term.Windows()) != 0 {
		t.Fatalf("window still open: %+v", e.term.Windows())
	}
	got := e.entry(t, "api")
	if got.Status != registry.StatusExited || got.SessionID != ent.SessionID || got.RepoPath != ent.RepoPath {
		t.Fatalf("entry %+v", got)
	}
}

func TestReq002SigtermAfterFifteenSeconds(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	claudePID := e.procs.nextClaudePID(ent)
	res, err := e.closer.Close(t.Context(), "api")
	if err != nil {
		t.Fatal(err)
	}
	if res.Method != MethodSigterm {
		t.Fatalf("method %q", res.Method)
	}
	if len(e.sig.sent) != 1 || e.sig.sent[0].pid != claudePID {
		t.Fatalf("signals %+v", e.sig.sent)
	}
	if waited := e.sig.sent[0].at.Sub(e.start); waited != 15*time.Second {
		t.Fatalf("SIGTERM after %s, want 15s", waited)
	}
	if len(e.term.Sent()) != 1 {
		t.Fatalf("typed %+v", e.term.Sent())
	}
	if len(e.term.Windows()) != 0 || e.entry(t, "api").Status != registry.StatusExited {
		t.Fatalf("window or entry not closed")
	}
}

// nextClaudePID returns the pid of the entry's claude process, as the fake built it.
func (f *fakeProcs) nextClaudePID(ent registry.Entry) int {
	for _, p := range f.byTTY[ent.TTY] {
		if strings.Contains(p.Command, ent.SessionID) {
			return p.PID
		}
	}
	return -1
}

func TestReq002WrongProcessRefuses(t *testing.T) {
	cases := map[string]string{
		"another claude session": "claude --session-id 99999999-9999-4999-8999-999999999999",
		"a non-shell program":    "vim notes.txt",
	}
	for name, cmd := range cases {
		t.Run(name, func(t *testing.T) {
			e := newCloseEnv(t)
			ent := e.session(t, "api")
			e.procs.byTTY[ent.TTY] = []Process{{PID: 5, Command: "-zsh"}, {PID: 6, Command: cmd}}
			_, err := e.closer.Close(t.Context(), "api")
			if !errors.Is(err, ErrWrongProcess) {
				t.Fatalf("error %v, want ErrWrongProcess", err)
			}
			if len(e.term.Sent()) != 0 || len(e.sig.sent) != 0 || len(e.term.Windows()) != 1 {
				t.Fatalf("acted: sent %+v, signals %+v, windows %d", e.term.Sent(), e.sig.sent, len(e.term.Windows()))
			}
			if e.entry(t, "api").Status != registry.StatusRunning {
				t.Fatal("entry changed")
			}
		})
	}
}

func TestReq002NoTTYRefuses(t *testing.T) {
	e := newCloseEnv(t)
	if err := e.reg.Add(registry.Entry{Name: "lost", SessionID: "s", Status: registry.StatusUnknown}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.closer.Close(t.Context(), "lost"); !errors.Is(err, ErrWrongProcess) {
		t.Fatalf("error %v", err)
	}
}

func TestReq002ChildProcessesDoNotRefuse(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	e.procs.byTTY[ent.TTY] = append(e.procs.byTTY[ent.TTY],
		Process{PID: 900, Command: "node /opt/mcp/server.js"},
		Process{PID: 901, Command: "/bin/bash -c sleep 1"})
	e.exitsOnSlash()
	if _, err := e.closer.Close(t.Context(), "api"); err != nil {
		t.Fatal(err)
	}
	if len(e.term.Sent()) != 1 {
		t.Fatalf("typed %+v", e.term.Sent())
	}
}

func TestReq002ShellsOnlyMeansEnded(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	e.procs.dropClaude(ent.TTY)
	res, err := e.closer.Close(t.Context(), "api")
	if err != nil {
		t.Fatal(err)
	}
	if res.Method != MethodEnded || len(e.term.Sent()) != 0 || len(e.sig.sent) != 0 {
		t.Fatalf("result %+v, sent %+v", res, e.term.Sent())
	}
	if len(e.term.Windows()) != 0 || e.entry(t, "api").Status != registry.StatusExited {
		t.Fatal("window or entry not closed")
	}
}

func TestReq002StillRunningLeavesWindowOpen(t *testing.T) {
	e := newCloseEnv(t)
	e.session(t, "api")
	e.sig.survive = true
	_, err := e.closer.Close(t.Context(), "api")
	if !errors.Is(err, ErrStillRunning) {
		t.Fatalf("error %v, want ErrStillRunning", err)
	}
	if len(e.term.Windows()) != 1 || e.entry(t, "api").Status != registry.StatusRunning {
		t.Fatal("window closed or entry changed")
	}
	if waited := e.clock.now.Sub(e.start); waited != 25*time.Second {
		t.Fatalf("waited %s, want 25s", waited)
	}
}

func TestReq002UnknownNameFails(t *testing.T) {
	e := newCloseEnv(t)
	e.session(t, "api")
	for _, name := range []string{"ap", "missing", ""} {
		if _, err := e.closer.Close(t.Context(), name); !errors.Is(err, registry.ErrNotFound) {
			t.Errorf("name %q: error %v, want ErrNotFound", name, err)
		}
	}
	if len(e.term.Sent()) != 0 {
		t.Fatal("typed for an unknown name")
	}
}

func TestReq002MissingWindowStillCloses(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	if err := e.term.Close(t.Context(), terminal.Window{ID: ent.WindowID}); err != nil {
		t.Fatal(err)
	}
	res, err := e.closer.Close(t.Context(), "api")
	if err != nil {
		t.Fatal(err)
	}
	if res.Method != MethodSigterm || len(e.term.Sent()) != 0 {
		t.Fatalf("result %+v, typed %+v", res, e.term.Sent())
	}
	if e.entry(t, "api").Status != registry.StatusExited {
		t.Fatal("entry not exited")
	}
}

func TestReq002ListFailureStopsBeforeActing(t *testing.T) {
	e := newCloseEnv(t)
	e.session(t, "api")
	e.term.ListErr = terminal.ErrPermission
	if _, err := e.closer.Close(t.Context(), "api"); !errors.Is(err, terminal.ErrPermission) {
		t.Fatalf("error %v", err)
	}
	if len(e.term.Sent()) != 0 || len(e.sig.sent) != 0 {
		t.Fatal("acted without a window list")
	}
}

func TestReq002ProcessReadFailure(t *testing.T) {
	e := newCloseEnv(t)
	e.session(t, "api")
	e.procs.err = errors.New("ps failed")
	if _, err := e.closer.Close(t.Context(), "api"); err == nil || !strings.Contains(err.Error(), "ps failed") {
		t.Fatalf("error %v", err)
	}
	if len(e.term.Sent()) != 0 {
		t.Fatal("typed after a failed read")
	}
}

func TestReq003CloseAllSkipsExited(t *testing.T) {
	e := newCloseEnv(t)
	e.session(t, "a")
	e.session(t, "b")
	e.session(t, "done")
	if err := e.reg.Update("done", func(en *registry.Entry) { en.Status = registry.StatusExited }); err != nil {
		t.Fatal(err)
	}
	e.exitsOnSlash()
	results, err := e.closer.CloseAll(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range results {
		got = append(got, fmt.Sprintf("%s:%s:%v", r.Name, r.Skipped, r.Err))
	}
	want := []string{"a::<nil>", "b::<nil>", "done:exited:<nil>"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("results %v, want %v", got, want)
	}
	if left := e.term.Windows(); len(left) != 1 {
		t.Fatalf("windows left %+v, want the exited entry", left)
	}
}

func TestReq003CloseAllContinuesAfterFailure(t *testing.T) {
	e := newCloseEnv(t)
	first := e.session(t, "a")
	e.session(t, "b")
	e.session(t, "c")
	e.procs.byTTY[first.TTY] = []Process{{PID: 7, Command: "vim"}}
	e.exitsOnSlash()
	results, err := e.closer.CloseAll(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 || !errors.Is(results[0].Err, ErrWrongProcess) || results[1].Err != nil || results[2].Err != nil {
		t.Fatalf("results %+v", results)
	}
	if len(e.term.Windows()) != 1 {
		t.Fatalf("windows %+v", e.term.Windows())
	}
	if !AnyFailed(results) {
		t.Fatal("AnyFailed is false")
	}
}

func TestReq003CloseAllEmpty(t *testing.T) {
	e := newCloseEnv(t)
	results, err := e.closer.CloseAll(t.Context())
	if err != nil || len(results) != 0 || AnyFailed(results) {
		t.Fatalf("results %+v, error %v", results, err)
	}
}

func TestReq002SessionIDMatch(t *testing.T) {
	id := "00000000-0000-4000-8000-000000000001"
	yes := []string{
		"claude --session-id " + id,
		"/usr/local/bin/claude --session-id=" + id + " --name x",
		"claude --resume " + id,
		"claude -r " + id,
		"node /opt/claude-code/cli.js --session-id " + id,
	}
	no := []string{
		"",
		"vim " + id,
		"claude --session-id 99999999-9999-4999-8999-999999999999",
		"/home/me/claude-notes/edit --session-id " + id,
		"claude --name " + id,
		"claude " + id,
	}
	for _, c := range yes {
		if !namesSession(c, id) {
			t.Errorf("no match for %q", c)
		}
	}
	for _, c := range no {
		if namesSession(c, id) {
			t.Errorf("match for %q", c)
		}
	}
}

func TestReq002ParsePS(t *testing.T) {
	out := []byte("  101 login -pf me\n  205 /bin/zsh -l\n\nbad line\n  300 claude --session-id abc\n")
	got := parsePS(out)
	if len(got) != 3 || got[0].PID != 101 || got[2].PID != 300 || got[2].Command != "claude --session-id abc" {
		t.Fatalf("parsed %+v", got)
	}
}

func TestReq002RealProcessesRejectBadTTY(t *testing.T) {
	p := NewProcesses()
	for _, tty := range []string{"", "/dev/", "-a", "/dev/-x"} {
		if _, err := p.OnTTY(tty); err == nil {
			t.Errorf("tty %q accepted", tty)
		}
	}
}

func TestReq002SignalRefusesLowPID(t *testing.T) {
	for _, pid := range []int{-1, 0, 1} {
		if err := (OSSignaler{}).Term(pid); err == nil {
			t.Errorf("pid %d accepted", pid)
		}
	}
}

func TestReq001WindowSourceAdapts(t *testing.T) {
	f := &terminal.Fake{Dir: filepath.Join(t.TempDir(), "l")}
	w, err := f.Open(t.Context(), terminal.OpenRequest{Name: "api", Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := WindowSource(f).Windows()
	if err != nil || len(got) != 1 || got[0].ID != w.ID || got[0].TTY != w.TTY || got[0].Title != w.Title {
		t.Fatalf("windows %+v: %v", got, err)
	}
	f.ListErr = terminal.ErrPermission
	if _, err := WindowSource(f).Windows(); !errors.Is(err, terminal.ErrPermission) {
		t.Fatalf("error %v", err)
	}
}

func TestReq002RealClockSleeps(t *testing.T) {
	c := realClock{}
	before := c.Now()
	c.Sleep(time.Millisecond)
	if !c.Now().After(before) {
		t.Fatal("clock did not move")
	}
}

// exitedEntry marks the entry exited and points it at the given window id.
func (e *closeEnv) exitedEntry(t *testing.T, name, windowID string) {
	t.Helper()
	err := e.reg.Update(name, func(en *registry.Entry) {
		en.Status = registry.StatusExited
		en.WindowID = windowID
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReq001ExitedRowSkipsReusedTTY(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	e.procs.dropClaude(ent.TTY)
	e.exitedEntry(t, "api", "gone")
	if _, err := e.closer.Close(t.Context(), "api"); err != nil {
		t.Fatal(err)
	}
	if left := e.term.Windows(); len(left) != 1 || left[0].TTY != ent.TTY {
		t.Fatalf("the shell window on the reused tty closed: %+v", left)
	}
	if e.entry(t, "api").Status != registry.StatusExited {
		t.Fatal("entry not exited")
	}
}

func TestReq001ExitedRowClosesWindowByIDAndTitle(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	e.procs.dropClaude(ent.TTY)
	e.exitedEntry(t, "api", ent.WindowID)
	if _, err := e.closer.Close(t.Context(), "api"); err != nil {
		t.Fatal(err)
	}
	if len(e.term.Windows()) != 0 {
		t.Fatalf("window still open: %+v", e.term.Windows())
	}
}

func TestReq001ExitedRowIgnoresWindowIDWithOtherTitle(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	other := e.session(t, "web")
	e.procs.dropClaude(ent.TTY)
	e.exitedEntry(t, "api", other.WindowID)
	if _, err := e.closer.Close(t.Context(), "api"); err != nil {
		t.Fatal(err)
	}
	if len(e.term.Windows()) != 2 {
		t.Fatalf("a window closed: %+v", e.term.Windows())
	}
}

func TestReq001RunningRowFindsWindowByTTY(t *testing.T) {
	e := newCloseEnv(t)
	ent := e.session(t, "api")
	e.procs.dropClaude(ent.TTY)
	if err := e.reg.Update("api", func(en *registry.Entry) { en.WindowID = "gone" }); err != nil {
		t.Fatal(err)
	}
	if _, err := e.closer.Close(t.Context(), "api"); err != nil {
		t.Fatal(err)
	}
	if len(e.term.Windows()) != 0 {
		t.Fatalf("window on the entry tty still open: %+v", e.term.Windows())
	}
}
