package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

type noWait struct{ now time.Time }

func (c *noWait) Now() time.Time        { return c.now }
func (c *noWait) Sleep(d time.Duration) { c.now = c.now.Add(d) }

// ttyProcs holds one process list for each tty.
type ttyProcs struct {
	mu    sync.Mutex
	byTTY map[string][]sessions.Process
}

func (p *ttyProcs) OnTTY(tty string) ([]sessions.Process, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]sessions.Process(nil), p.byTTY[tty]...), nil
}

type closeCLIEnv struct {
	reg   *registry.Registry
	term  *terminal.Fake
	procs *ttyProcs
	n     int
}

// newCloseCLIEnv points the close command at fakes and a temporary registry.
func newCloseCLIEnv(t *testing.T) *closeCLIEnv {
	t.Helper()
	e := &closeCLIEnv{
		reg:   registry.Open(t.TempDir()),
		term:  &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
		procs: &ttyProcs{byTTY: map[string][]sessions.Process{}},
	}
	e.term.OnSend = func(w terminal.Window, _ string) {
		e.procs.mu.Lock()
		defer e.procs.mu.Unlock()
		e.procs.byTTY[w.TTY] = nil
	}
	saved := newCloser
	newCloser = func() (*sessions.Closer, error) {
		return &sessions.Closer{Terminal: e.term, Registry: e.reg, Procs: e.procs, Clock: &noWait{now: time.Unix(0, 0)}}, nil
	}
	t.Cleanup(func() { newCloser = saved })
	return e
}

func (e *closeCLIEnv) add(t *testing.T, name string, hub bool) {
	t.Helper()
	e.n++
	id := fmt.Sprintf("00000000-0000-4000-8000-%012d", e.n)
	w, err := e.term.Open(t.Context(), terminal.OpenRequest{Name: name, Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.reg.Add(registry.Entry{Name: name, RepoPath: "/work/" + name, SessionID: id, WindowID: w.ID, TTY: w.TTY, Status: registry.StatusRunning, Hub: hub}); err != nil {
		t.Fatal(err)
	}
	e.procs.byTTY[w.TTY] = []sessions.Process{{PID: 10 + e.n, Command: "claude --session-id " + id}}
}

func TestReq002CloseOneJSON(t *testing.T) {
	e := newCloseCLIEnv(t)
	e.add(t, "api", false)
	out, errOut, code := run("close", "api", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct{ Name, SessionID, Method string }
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Name != "api" || got.Method != "exit" || got.SessionID == "" {
		t.Fatalf("out %q: %v", out, err)
	}
	if len(e.term.Windows()) != 0 {
		t.Fatal("window still open")
	}
	list, _ := e.reg.List()
	if list[0].Status != registry.StatusExited {
		t.Fatalf("entry %+v", list[0])
	}
}

func TestReq002CloseOneText(t *testing.T) {
	e := newCloseCLIEnv(t)
	e.add(t, "api", false)
	out, _, code := run("close", "api")
	if code != 0 || !strings.Contains(out, "Closed session api") {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq002CloseUnknownNameExitsOne(t *testing.T) {
	newCloseCLIEnv(t)
	_, errOut, code := run("close", "missing")
	if code != 1 || !strings.Contains(errOut, "missing") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq002CloseWrongProcessExitsOne(t *testing.T) {
	e := newCloseCLIEnv(t)
	e.add(t, "api", false)
	ent, _ := e.reg.List()
	e.procs.byTTY[ent[0].TTY] = []sessions.Process{{PID: 9, Command: "vim"}}
	_, errOut, code := run("close", "api")
	if code != 1 || !strings.Contains(errOut, "another program") || len(e.term.Sent()) != 0 {
		t.Fatalf("code %d, stderr %q, sent %+v", code, errOut, e.term.Sent())
	}
}

func TestReq002CloseUsage(t *testing.T) {
	newCloseCLIEnv(t)
	for _, args := range [][]string{{"close"}, {"close", "a", "b"}, {"close", "--bogus"}, {"close", "--all", "api"}} {
		if _, _, code := run(args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}

func TestReq003CloseAllJSON(t *testing.T) {
	e := newCloseCLIEnv(t)
	e.add(t, "a", false)
	e.add(t, "hub", true)
	e.add(t, "b", false)
	out, errOut, code := run("close", "--all", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Results []struct {
			Name    string
			Ok      bool
			Skipped string
			Method  string
			Error   string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Results) != 3 {
		t.Fatalf("out %q: %v", out, err)
	}
	r := got.Results
	if !r[0].Ok || r[0].Method != "exit" || !r[1].Ok || r[2].Name != "hub" || r[2].Skipped != "hub" || r[2].Ok {
		t.Fatalf("results %+v", r)
	}
	if len(e.term.Windows()) != 1 {
		t.Fatalf("windows %+v, want the hub only", e.term.Windows())
	}
}

func TestReq003CloseAllReportsFailureAndExitsOne(t *testing.T) {
	e := newCloseCLIEnv(t)
	e.add(t, "a", false)
	e.add(t, "b", false)
	ent, _ := e.reg.List()
	e.procs.byTTY[ent[0].TTY] = []sessions.Process{{PID: 9, Command: "vim"}}
	out, _, code := run("close", "--all")
	if code != 1 || !strings.Contains(out, "Failed a:") || !strings.Contains(out, "Closed session b") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if len(e.term.Windows()) != 1 {
		t.Fatalf("windows %+v", e.term.Windows())
	}
}

func TestReq003CloseAllEmpty(t *testing.T) {
	newCloseCLIEnv(t)
	out, _, code := run("close", "--all")
	if code != 0 || !strings.Contains(out, "no sessions") {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq002CloseWiringError(t *testing.T) {
	saved := newCloser
	newCloser = func() (*sessions.Closer, error) { return nil, errors.New("no home") }
	t.Cleanup(func() { newCloser = saved })
	if _, errOut, code := run("close", "api"); code != 1 || !strings.Contains(errOut, "no home") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq001ClosePrunesLaunchers(t *testing.T) {
	e := newCloseCLIEnv(t)
	e.add(t, "api", false)
	var seen []registry.Entry
	saved := pruneLaunchers
	pruneLaunchers = func(entries []registry.Entry) { seen = entries }
	t.Cleanup(func() { pruneLaunchers = saved })
	if _, _, code := run("close", "api"); code != 0 {
		t.Fatalf("code %d", code)
	}
	if len(seen) != 1 || seen[0].Status != registry.StatusExited {
		t.Fatalf("prune saw %+v", seen)
	}
}
