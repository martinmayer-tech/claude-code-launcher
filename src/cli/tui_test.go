package cli

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

// tuiStarts swaps the starter and the terminal check. It returns the count.
func tuiStarts(t *testing.T, terminal bool, err error) *int {
	t.Helper()
	n := 0
	savedStart, savedTerm := startTUI, stdoutIsTerminal
	startTUI = func(*Context) error { n++; return err }
	stdoutIsTerminal = func(any) bool { return terminal }
	t.Cleanup(func() { startTUI, stdoutIsTerminal = savedStart, savedTerm })
	return &n
}

func TestReq005NoArgumentsStartTheTUI(t *testing.T) {
	n := tuiStarts(t, true, nil)
	out, _, code := run()
	if code != 0 || *n != 1 || strings.Contains(out, "Usage:") {
		t.Fatalf("code %d, starts %d, out %q", code, *n, out)
	}
}

func TestReq005TUICommandStartsTheTUI(t *testing.T) {
	n := tuiStarts(t, true, nil)
	if _, _, code := run("tui"); code != 0 || *n != 1 {
		t.Fatalf("code %d, starts %d", code, *n)
	}
}

func TestReq005HelpStillPrints(t *testing.T) {
	n := tuiStarts(t, true, nil)
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}} {
		out, _, code := run(args...)
		if code != 0 || !strings.Contains(out, "Usage:") || !strings.Contains(out, "tui") {
			t.Errorf("%v: code %d, out %q", args, code, out)
		}
	}
	if *n != 0 {
		t.Errorf("help started the TUI %d times", *n)
	}
}

func TestReq005APipePrintsHelp(t *testing.T) {
	n := tuiStarts(t, false, nil)
	out, _, code := run()
	if code != 0 || *n != 0 || !strings.Contains(out, "Usage:") {
		t.Fatalf("code %d, starts %d, out %q", code, *n, out)
	}
}

func TestReq005JSONPrintsHelp(t *testing.T) {
	n := tuiStarts(t, true, nil)
	out, _, code := run("--json")
	if code != 0 || *n != 0 || !strings.Contains(out, `"commands"`) {
		t.Fatalf("code %d, starts %d, out %q", code, *n, out)
	}
}

func TestReq005TUICommandNeedsATerminal(t *testing.T) {
	n := tuiStarts(t, false, nil)
	_, errOut, code := run("tui")
	if code != 1 || *n != 0 || !strings.Contains(errOut, "terminal") {
		t.Fatalf("code %d, starts %d, stderr %q", code, *n, errOut)
	}
}

func TestReq005TUICommandUsage(t *testing.T) {
	n := tuiStarts(t, true, nil)
	for _, args := range [][]string{{"tui", "extra"}, {"tui", "--json"}} {
		if _, _, code := run(args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
	if *n != 0 {
		t.Errorf("a usage error started the TUI")
	}
}

func TestReq005AStartErrorExitsOne(t *testing.T) {
	tuiStarts(t, true, errors.New("no tty"))
	_, errOut, code := run()
	if code != 1 || !strings.Contains(errOut, "no tty") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq005TheTerminalCheckRejectsAPlainBuffer(t *testing.T) {
	if isTerminal(&strings.Builder{}) {
		t.Error("a builder counted as a terminal")
	}
	if isTerminal(nil) {
		t.Error("nil counted as a terminal")
	}
}

func TestReq001BackendListsProjects(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "app")
	seedProject(t, e.data, "app", repo, true)
	got, err := tuiBackend{}.Projects()
	if err != nil || len(got) != 1 || got[0].Name != "app" || got[0].Path != repo || !got[0].RemoteControl {
		t.Fatalf("projects %+v, err %v", got, err)
	}
}

func TestReq001BackendListsSessions(t *testing.T) {
	e := newListEnv(t)
	e.add(t, "api", true)
	got, err := tuiBackend{}.Sessions()
	if err != nil || len(got) != 1 || got[0].Name != "api" || got[0].Status != "running" || got[0].Repo != "/work/api" {
		t.Fatalf("sessions %+v, err %v", got, err)
	}
}

func TestReq002BackendOpensAProject(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "app")
	seedProject(t, e.data, "app", repo, false)
	text, err := tuiBackend{}.Open("app")
	if err != nil || !strings.Contains(text, "Opened session app") || len(e.term.Windows()) != 1 {
		t.Fatalf("text %q, err %v, windows %d", text, err, len(e.term.Windows()))
	}
}

func TestReq002BackendOpenNamesProjectAdd(t *testing.T) {
	newOpenEnv(t)
	_, err := tuiBackend{}.Open("missing")
	if err == nil || !strings.Contains(err.Error(), "ccl project add") {
		t.Fatalf("err %v", err)
	}
}

func TestReq002BackendListsAndResumesPastSessions(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "new-1", "Newer work", time.Minute)
	past, err := tuiBackend{}.PastSessions("proj")
	if err != nil || len(past) != 1 || past[0].ID != "new-1" || past[0].Title != "Newer work" {
		t.Fatalf("past %+v, err %v", past, err)
	}
	text, err := tuiBackend{}.Resume("proj", "new-1")
	if err != nil || !strings.Contains(text, "Resumed session new-1") {
		t.Fatalf("text %q, err %v", text, err)
	}
	if len(env.term.Windows()) != 1 {
		t.Errorf("windows %d, want 1", len(env.term.Windows()))
	}
}

func TestReq002BackendResumeRejectsAnUnknownSession(t *testing.T) {
	newResumeEnv(t)
	if _, err := (tuiBackend{}).Resume("proj", "nope"); err == nil {
		t.Fatal("an unknown session resumed")
	}
	if _, err := (tuiBackend{}).PastSessions("missing"); err == nil {
		t.Fatal("an unknown project listed sessions")
	}
}

func TestReq003BackendClosesASession(t *testing.T) {
	e := newCloseCLIEnv(t)
	e.add(t, "api")
	text, err := tuiBackend{}.Close("api")
	if err != nil || !strings.Contains(text, "Closed session api") || len(e.term.Windows()) != 0 {
		t.Fatalf("text %q, err %v, windows %d", text, err, len(e.term.Windows()))
	}
	if _, err := (tuiBackend{}).Close("missing"); err == nil {
		t.Fatal("an unknown session closed")
	}
}

func TestReq004BackendSnapshotsAndRestores(t *testing.T) {
	e := newJobEnv(t, "api", "web")
	text, err := tuiBackend{}.Snapshot()
	if err != nil || strings.Contains(text, "\n") || !strings.Contains(text, "api") || !strings.Contains(text, "web") {
		t.Fatalf("snapshot text %q, err %v", text, err)
	}
	text, err = tuiBackend{}.Restore()
	if err != nil || e.opener.opens["api"] != 1 || e.opener.opens["web"] != 1 {
		t.Fatalf("restore text %q, err %v, opens %v", text, err, e.opener.opens)
	}
}

func TestReq004BackendSnapshotWithNothingRunning(t *testing.T) {
	newJobEnv(t)
	text, err := tuiBackend{}.Snapshot()
	if err != nil || text != "no running sessions" {
		t.Fatalf("text %q, err %v", text, err)
	}
	text, err = tuiBackend{}.Restore()
	if err != nil || text != "The job reads done." {
		t.Fatalf("text %q, err %v", text, err)
	}
}

func TestReq004BackendRestoreWithNoJob(t *testing.T) {
	newJobEnv(t)
	text, err := tuiBackend{}.Restore()
	if err != nil || text != "No job is waiting." {
		t.Fatalf("text %q, err %v", text, err)
	}
}

func TestReq004BackendReportsAFailedClose(t *testing.T) {
	e := newJobEnv(t, "api")
	e.closer.fail["api"] = errors.New("stuck")
	_, err := tuiBackend{}.Snapshot()
	if err == nil || !strings.Contains(err.Error(), "api") {
		t.Fatalf("err %v", err)
	}
}

var _ tui.Backend = tuiBackend{}

func TestReq001BackendStartsTheUpdateJob(t *testing.T) {
	e := newUpdateEnv(t)
	text, err := tuiBackend{}.Update()
	if err != nil || !strings.Contains(text, "update") || strings.Contains(text, "\n") {
		t.Fatalf("text %q, err %v", text, err)
	}
	if len(e.launch.calls) != 1 || e.launch.calls[0].Args[0] != "bootstrap" {
		t.Fatalf("launchctl calls = %+v", e.launch.calls)
	}
	e.launch.err = errors.New("launchctl failed")
	if _, err := (tuiBackend{}).Update(); err == nil {
		t.Fatal("a failed launch reported success")
	}
}

func writeUpdateStatus(t *testing.T, dir string, st lifecycle.Status) {
	t.Helper()
	st.SchemaVersion = lifecycle.SchemaVersion
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lifecycle.StatusPath(dir), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReq001BackendReportsTheJobState(t *testing.T) {
	e := newUpdateEnv(t)
	since := time.Now()
	state, err := tuiBackend{}.UpdateStatus(since)
	if err != nil || state.Done {
		t.Fatalf("no file: %+v, err %v", state, err)
	}
	fin := since.Add(time.Minute)
	cases := []struct {
		name       string
		st         lifecycle.Status
		done, fail bool
		text       string
	}{
		{"running", lifecycle.Status{State: lifecycle.StatusRunning, StartedAt: since.Add(time.Second)}, false, false, ""},
		{"an older job", lifecycle.Status{State: lifecycle.StatusDone, Outcome: lifecycle.OutcomeUpgraded, StartedAt: since.Add(-time.Hour), FinishedAt: &fin}, false, false, ""},
		{"upgraded", lifecycle.Status{State: lifecycle.StatusDone, Outcome: lifecycle.OutcomeUpgraded, VersionBefore: "2.1.1", VersionAfter: "2.1.2", StartedAt: since.Add(time.Second), FinishedAt: &fin, Detail: "3 sessions reopened, 0 still open"}, true, false, "2.1.1 to 2.1.2"},
		{"unchanged", lifecycle.Status{State: lifecycle.StatusDone, Outcome: lifecycle.OutcomeUnchanged, StartedAt: since.Add(time.Second), FinishedAt: &fin}, true, false, "unchanged"},
		{"failed", lifecycle.Status{State: lifecycle.StatusDone, Outcome: lifecycle.OutcomeFailed, StartedAt: since.Add(time.Second), FinishedAt: &fin, Detail: "brew failed"}, true, true, "brew failed"},
	}
	for _, c := range cases {
		writeUpdateStatus(t, e.dir, c.st)
		got, err := tuiBackend{}.UpdateStatus(since)
		if err != nil || got.Done != c.done || got.Failed != c.fail || !strings.Contains(got.Text, c.text) || strings.Contains(got.Text, "\n") {
			t.Errorf("%s: %+v, err %v", c.name, got, err)
		}
	}
}
