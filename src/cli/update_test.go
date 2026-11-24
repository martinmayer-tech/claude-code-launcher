package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

type callRunner struct {
	calls []lifecycle.Cmd
	err   error
}

func (c *callRunner) Run(_ context.Context, cmd lifecycle.Cmd) (string, error) {
	c.calls = append(c.calls, cmd)
	return "", c.err
}

// updateEnv points the update commands at fakes and a temporary folder.
type updateEnv struct {
	dir      string
	launch   *callRunner
	bootouts *callRunner
}

func newUpdateEnv(t *testing.T, names ...string) *updateEnv {
	t.Helper()
	e := &updateEnv{dir: filepath.Join(t.TempDir(), "ccl"), launch: &callRunner{}, bootouts: &callRunner{}}
	var entries []registry.Entry
	for _, n := range names {
		entries = append(entries, registry.Entry{Name: n, RepoPath: "/work/" + n, SessionID: "id-" + n, Status: registry.StatusRunning, Hub: n == "hub"})
	}
	opener := fakeJobOpener{opens: map[string]int{}, fail: map[string]error{}}
	savedL, savedU, savedR := newLauncher, newUpdater, bootoutRunner
	newLauncher = func() (*lifecycle.Launcher, error) {
		return &lifecycle.Launcher{Dir: e.dir, Exe: "/usr/local/bin/ccl", UID: 501, Home: "/Users/t", Path: "/usr/bin", Runner: e.launch, Now: time.Now}, nil
	}
	newUpdater = func(log io.Writer) (*lifecycle.Updater, error) {
		job := &lifecycle.Job{Dir: e.dir, Registry: fakeEntries{entries}, Closer: fakeJobCloser{fail: map[string]error{}}, Reopener: opener, RepoExists: func(string) bool { return true }}
		runner := &callRunner{}
		return &lifecycle.Updater{Job: job, Runner: runner, BrewPath: "/opt/homebrew/bin/brew", ClaudePath: "/usr/bin/claude", Log: log}, nil
	}
	bootoutRunner = e.bootouts
	t.Cleanup(func() { newLauncher, newUpdater, bootoutRunner = savedL, savedU, savedR })
	return e
}

func TestReq004UpdateAndRestartPrintTheJobID(t *testing.T) {
	e := newUpdateEnv(t)
	for _, kind := range []string{"update", "restart"} {
		out, errOut, code := run(kind, "--json")
		if code != 0 {
			t.Fatalf("%s: exit %d, stderr %q", kind, code, errOut)
		}
		var got struct{ ID, Kind string }
		if err := json.Unmarshal([]byte(out), &got); err != nil || !lifecycle.ValidID(got.ID) || got.Kind != kind {
			t.Fatalf("%s: stdout %q, err %v", kind, out, err)
		}
	}
	if len(e.launch.calls) != 2 || e.launch.calls[0].Args[0] != "bootstrap" {
		t.Fatalf("launchctl calls = %+v", e.launch.calls)
	}
	out, _, code := run("update")
	if code != 0 || !strings.Contains(out, "update.json") {
		t.Fatalf("text output %q, exit %d", out, code)
	}
}

func TestReq004UpdateRejectsArguments(t *testing.T) {
	newUpdateEnv(t)
	for _, kind := range []string{"update", "restart"} {
		if _, errOut, code := run(kind, "now"); code != 2 || !strings.Contains(errOut, "usage") {
			t.Fatalf("%s: exit %d, stderr %q", kind, code, errOut)
		}
	}
}

func TestReq004LaunchFailuresExitOne(t *testing.T) {
	e := newUpdateEnv(t)
	e.launch.err = errors.New("bootstrap failed")
	if _, errOut, code := run("update"); code != 1 || !strings.Contains(errOut, "bootstrap failed") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	newLauncher = func() (*lifecycle.Launcher, error) { return nil, errors.New("no home") }
	if _, errOut, code := run("restart"); code != 1 || !strings.Contains(errOut, "no home") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestReq004HelpOmitsTheHiddenCommand(t *testing.T) {
	out, _, code := run("--help")
	if code != 0 || strings.Contains(out, "job-run") || !strings.Contains(out, "update") || !strings.Contains(out, "restart") {
		t.Fatalf("exit %d, help %q", code, out)
	}
	if out, _, _ := run("--help", "--json"); strings.Contains(out, "job-run") {
		t.Fatalf("JSON help lists job-run: %s", out)
	}
}

func TestReq004JobRunRunsTheUpdaterAndBootsOut(t *testing.T) {
	e := newUpdateEnv(t, "api", "hub")
	id := "0123456789abcdef"
	out, errOut, code := run("job-run", "restart", id)
	if code != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	st, ok, err := lifecycle.ReadStatus(e.dir)
	if err != nil || !ok || st.State != lifecycle.StatusDone || st.Outcome != lifecycle.OutcomeRestarted || st.ID != id {
		t.Fatalf("status %+v ok %v err %v", st, ok, err)
	}
	if len(e.bootouts.calls) != 1 || !strings.HasSuffix(e.bootouts.calls[0].Args[1], "com.ccl.job."+id) {
		t.Fatalf("bootout calls = %+v", e.bootouts.calls)
	}
}

func TestReq004JobRunRejectsBadArguments(t *testing.T) {
	e := newUpdateEnv(t)
	for _, args := range [][]string{{"job-run"}, {"job-run", "update"}, {"job-run", "rm", "0123456789abcdef"}, {"job-run", "update", "../x"}} {
		if _, _, code := run(args...); code != 2 {
			t.Fatalf("%v: exit %d, want 2", args, code)
		}
	}
	if len(e.bootouts.calls) != 0 {
		t.Fatalf("bootout ran for a bad call: %+v", e.bootouts.calls)
	}
}

func TestReq004JobRunExitsOneWhenASessionStaysClosed(t *testing.T) {
	e := newUpdateEnv(t, "api")
	saved := newUpdater
	newUpdater = func(log io.Writer) (*lifecycle.Updater, error) {
		u, _ := saved(log)
		u.Job.Reopener = fakeJobOpener{opens: map[string]int{}, fail: map[string]error{"api": errors.New("no window")}}
		return u, nil
	}
	t.Cleanup(func() { newUpdater = saved })
	if _, _, code := run("job-run", "restart", "0123456789abcdef"); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if len(e.bootouts.calls) != 1 {
		t.Fatalf("bootout calls = %+v", e.bootouts.calls)
	}
}

func TestReq004JobRunReportsASetupError(t *testing.T) {
	newUpdateEnv(t)
	newUpdater = func(io.Writer) (*lifecycle.Updater, error) { return nil, errors.New("no data folder") }
	if _, errOut, code := run("job-run", "update", "0123456789abcdef"); code != 1 || !strings.Contains(errOut, "no data folder") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestReq004DefaultsWireTheRealPieces(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	l, err := defaultLauncher()
	if err != nil || l.Exe == "" || l.Dir == "" || l.Home == "" || !strings.Contains(l.Path, "/opt/homebrew/bin") || l.UID != currentUID() {
		t.Fatalf("launcher %+v err %v", l, err)
	}
	u, err := defaultUpdater(io.Discard)
	if err != nil || u.Job == nil || u.Job.Dir != l.Dir {
		t.Fatalf("updater %+v err %v", u, err)
	}
}
