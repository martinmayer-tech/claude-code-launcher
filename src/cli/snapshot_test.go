package cli

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
)

type fakeEntries struct{ entries []registry.Entry }

func (f fakeEntries) Reconcile() ([]registry.Entry, error) { return f.entries, nil }

type fakeJobCloser struct{ fail map[string]error }

func (f fakeJobCloser) Close(_ context.Context, name string) (sessions.CloseResult, error) {
	return sessions.CloseResult{Name: name}, f.fail[name]
}

type fakeJobOpener struct {
	opens map[string]int
	fail  map[string]error
}

func (f fakeJobOpener) Resume(_ context.Context, req resume.Request) (resume.Result, error) {
	if err := f.fail[req.Name]; err != nil {
		return resume.Result{}, err
	}
	f.opens[req.Name]++
	return resume.Result{Name: req.Name}, nil
}

type jobEnv struct {
	opener fakeJobOpener
	closer fakeJobCloser
}

// newJobEnv points snapshot and restore at fakes and a temporary folder.
func newJobEnv(t *testing.T, names ...string) *jobEnv {
	t.Helper()
	e := &jobEnv{opener: fakeJobOpener{opens: map[string]int{}, fail: map[string]error{}}, closer: fakeJobCloser{fail: map[string]error{}}}
	var entries []registry.Entry
	for _, n := range names {
		entries = append(entries, registry.Entry{Name: n, RepoPath: "/work/" + n, SessionID: "id-" + n, Status: registry.StatusRunning})
	}
	dir := filepath.Join(t.TempDir(), "ccl")
	saved := newJob
	newJob = func() (*lifecycle.Job, error) {
		return &lifecycle.Job{Dir: dir, Registry: fakeEntries{entries}, Closer: e.closer, Reopener: e.opener, RepoExists: func(string) bool { return true }}, nil
	}
	t.Cleanup(func() { newJob = saved })
	listDir := t.TempDir()
	savedLister := newLister
	newLister = func() (*registry.Registry, error) {
		return registry.Open(listDir, registry.WithWindowLister(restartNoWindows{}), registry.WithProcessLister(restartNoProcs{}), registry.WithSessionStates(nil)), nil
	}
	t.Cleanup(func() { newLister = savedLister })
	return e
}

func TestReq002SnapshotJSON(t *testing.T) {
	newJobEnv(t, "api", "web")
	out, errOut, code := run("snapshot", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	var got struct {
		Phase    string `json:"phase"`
		Sessions []struct {
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output %q: %v", out, err)
	}
	if got.Phase != "closed" || len(got.Sessions) != 2 || got.Sessions[0].Name != "api" || got.Sessions[1].State != "closed" {
		t.Fatalf("report = %+v", got)
	}
}

func TestReq002SnapshotText(t *testing.T) {
	newJobEnv(t, "api")
	out, _, code := run("snapshot")
	if code != 0 || !strings.Contains(out, "api") || !strings.Contains(out, "closed") || !strings.Contains(out, "ccl restore") {
		t.Fatalf("exit %d, output %q", code, out)
	}
}

func TestReq002SnapshotWithNoSessions(t *testing.T) {
	newJobEnv(t)
	out, _, code := run("snapshot")
	if code != 0 || !strings.Contains(out, "no running sessions") {
		t.Fatalf("exit %d, output %q", code, out)
	}
}

func TestReq002SnapshotCloseFailureExits1(t *testing.T) {
	e := newJobEnv(t, "a", "b")
	e.closer.fail["a"] = errors.New("wrong process")
	out, _, code := run("snapshot")
	if code != 1 || !strings.Contains(out, "wrong process") || !strings.Contains(out, "b") {
		t.Fatalf("exit %d, output %q", code, out)
	}
}

func TestReq002SnapshotRefusesWhileAJobIsOpen(t *testing.T) {
	newJobEnv(t, "a")
	if _, _, code := run("snapshot"); code != 0 {
		t.Fatalf("first snapshot exit %d", code)
	}
	_, errOut, code := run("snapshot")
	if code != 1 || !strings.Contains(errOut, "ccl restore") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestReq002SnapshotRejectsArguments(t *testing.T) {
	newJobEnv(t)
	for _, args := range [][]string{{"snapshot", "now"}, {"snapshot", "--all"}} {
		if _, _, code := run(args...); code != 2 {
			t.Fatalf("%v exit %d, want 2", args, code)
		}
	}
}

func TestReq002SnapshotWiringFailureExits1(t *testing.T) {
	saved := newJob
	newJob = func() (*lifecycle.Job, error) { return nil, errors.New("no home") }
	t.Cleanup(func() { newJob = saved })
	if _, errOut, code := run("snapshot"); code != 1 || !strings.Contains(errOut, "no home") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}
