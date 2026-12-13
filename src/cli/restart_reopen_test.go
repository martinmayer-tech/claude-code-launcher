package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
)

// REQ-002 (feature 0000121-reopen-sessions-after-a-restart): restore reopens
// the sessions that a restart ended.

// reopenEnv is a resume environment with a registry that restore can read and
// no waiting snapshot job. The project "proj" holds env.repo.
type reopenEnv struct {
	*resumeEnv
	dir string
}

func newReopenEnv(t *testing.T) *reopenEnv {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	newJobEnv(t)
	list := newListEnv(t)
	e := &reopenEnv{resumeEnv: newResumeEnv(t), dir: list.dir}
	newLister = func() (*registry.Registry, error) {
		return registry.Open(e.dir,
			registry.WithWindowLister(restartNoWindows{}),
			registry.WithProcessLister(restartNoProcs{}),
			registry.WithSessionStates(nil),
			registry.WithExternalSource(list.externals)), nil
	}
	e.reg = registry.Open(e.dir)
	savedPrune := pruneLaunchers
	pruneLaunchers = func([]registry.Entry) {}
	t.Cleanup(func() { pruneLaunchers = savedPrune })
	return e
}

// flag records an exited entry that a restart ended.
func (e *reopenEnv) flag(t *testing.T, name, repo, id string) {
	t.Helper()
	err := e.reg.Add(registry.Entry{
		Name: name, RepoPath: repo, SessionID: id,
		Status: registry.StatusExited, EndedAtRestart: true,
	})
	if err != nil {
		t.Fatal(err)
	}
}

// flagged returns the names of the entries that still hold the flag.
func (e *reopenEnv) flagged(t *testing.T) string {
	t.Helper()
	entries, err := e.reg.List()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, x := range entries {
		if x.EndedAtRestart {
			names = append(names, x.Name)
		}
	}
	return strings.Join(names, ",")
}

// launchers returns the text of every launcher that a window ran.
func (e *reopenEnv) launchers(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, w := range e.term.Windows() {
		body, err := os.ReadFile(w.Launcher)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(body))
	}
	return out
}

// twoFlagged flags "api" in proj and "web" in a project with Remote Control on.
func twoFlagged(t *testing.T) *reopenEnv {
	t.Helper()
	e := newReopenEnv(t)
	web, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	seedProject(t, e.data, "webproj", web, true)
	e.flag(t, "api", e.repo, "id-api")
	e.flag(t, "web", web, "id-web")
	return e
}

func TestReq002RestoreReopensEachFlaggedSessionOnce(t *testing.T) {
	e := twoFlagged(t)
	out, errOut, code := run("restore")
	if code != 0 || !strings.Contains(out, "Reopened api") || !strings.Contains(out, "Reopened web") {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, errOut)
	}
	scripts := e.launchers(t)
	if len(scripts) != 2 {
		t.Fatalf("%d windows, want 2", len(scripts))
	}
	all := strings.Join(scripts, "\n")
	for _, want := range []string{"'--resume' 'id-api' '--name' 'api'", "'--resume' 'id-web' '--name' 'web' '--remote-control' 'web'"} {
		if !strings.Contains(all, want) {
			t.Errorf("launchers lack %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "'--remote-control' 'api'") {
		t.Errorf("api has Remote Control on:\n%s", all)
	}
	if got := e.flagged(t); got != "" {
		t.Fatalf("still flagged: %s", got)
	}
	out, _, code = run("restore")
	if code != 0 || !strings.Contains(out, "No job is waiting.") || len(e.term.Windows()) != 2 {
		t.Fatalf("second run: exit %d, output %q, %d windows", code, out, len(e.term.Windows()))
	}
}

func TestReq002RestoreJSONHoldsSessions(t *testing.T) {
	twoFlagged(t)
	out, errOut, code := run("restore", "--json")
	var got struct {
		Sessions []map[string]any `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("exit %d, output %q, stderr %q, err %v", code, out, errOut, err)
	}
	if len(got.Sessions) != 2 {
		t.Fatalf("sessions %v", got.Sessions)
	}
}

func TestReq002RestoreMatchesAProjectThroughASymlink(t *testing.T) {
	e := newReopenEnv(t)
	target, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	seedProject(t, e.data, "linked", link, false)
	e.flag(t, "api", target, "id-api")
	out, errOut, code := run("restore")
	if code != 0 || !strings.Contains(out, "Reopened api") {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, errOut)
	}
}

func TestReq002RestoreFailureLeavesTheOthers(t *testing.T) {
	e := newReopenEnv(t)
	e.flag(t, "lost", "/work/nowhere", "id-lost")
	e.flag(t, "noid", e.repo, "")
	e.flag(t, "good", e.repo, "id-good")
	out, errOut, code := run("restore")
	if code != 1 {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, errOut)
	}
	for _, want := range []string{
		"Reopened good",
		"Not reopened lost: no project for /work/nowhere",
		"Not reopened noid: no session id",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
	if got := e.flagged(t); got != "lost,noid" {
		t.Fatalf("flagged %q, want lost,noid", got)
	}
}

func TestReq002RestoreNamesAResumeError(t *testing.T) {
	e := newReopenEnv(t)
	e.flag(t, "api", e.repo, "id-api")
	newResumer = func() (*resume.Resumer, error) {
		return &resume.Resumer{Terminal: e.term, Registry: e.reg, Procs: deadProcs{}, Sleep: func(time.Duration) {}}, nil
	}
	out, errOut, code := run("restore")
	if code != 1 || !strings.Contains(out, "Not reopened api: "+resume.ErrResumeFailed.Error()) {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, errOut)
	}
	if got := e.flagged(t); got != "api" {
		t.Fatalf("flagged %q, want api", got)
	}
}

func TestReq002RestoreCountsARunningSessionAsReopened(t *testing.T) {
	e := newReopenEnv(t)
	e.flag(t, "api", e.repo, "id-api")
	e.procs.all = []string{"claude --resume id-api"}
	out, errOut, code := run("restore")
	if code != 0 || !strings.Contains(out, "Reopened api") {
		t.Fatalf("exit %d, output %q, stderr %q", code, out, errOut)
	}
	if got := e.flagged(t); got != "" || len(e.term.Windows()) != 0 {
		t.Fatalf("flagged %q, %d windows", got, len(e.term.Windows()))
	}
}

func TestReq002RestoreRunsUnderTheJobLock(t *testing.T) {
	e := newReopenEnv(t)
	e.flag(t, "api", e.repo, "id-api")
	job, err := newJob()
	if err != nil {
		t.Fatal(err)
	}
	release, err := lifecycle.TakeLock(job.Dir)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	_, errOut, code := run("restore")
	if code != 1 || errOut == "" || len(e.term.Windows()) != 0 || e.flagged(t) != "api" {
		t.Fatalf("exit %d, stderr %q, %d windows", code, errOut, len(e.term.Windows()))
	}
}

// A waiting job restores as before. This guard passes before the feature.
func TestReq002RestoreWithAWaitingJobLeavesFlaggedSessions(t *testing.T) {
	e := newReopenEnv(t)
	e.flag(t, "old", e.repo, "id-old")
	jobs := newJobEnv(t, "web")
	if _, _, code := run("snapshot"); code != 0 {
		t.Fatalf("snapshot exit %d", code)
	}
	out, _, code := run("restore")
	if code != 0 || jobs.opener.opens["web"] != 1 || strings.Contains(out, "old") {
		t.Fatalf("exit %d, output %q, opens %v", code, out, jobs.opener.opens)
	}
	if len(e.term.Windows()) != 0 || e.flagged(t) != "old" {
		t.Fatalf("%d windows, flagged %q", len(e.term.Windows()), e.flagged(t))
	}
}

func TestReq002TUIRestoreReopensTheFlaggedSessions(t *testing.T) {
	e := twoFlagged(t)
	text, err := (tuiBackend{}).Restore()
	if err != nil || !strings.Contains(text, "Reopened api") || !strings.Contains(text, "; Reopened web") {
		t.Fatalf("text %q, err %v", text, err)
	}
	text, err = (tuiBackend{}).Restore()
	if err != nil || text != "No job is waiting." || len(e.term.Windows()) != 2 {
		t.Fatalf("second: text %q, err %v, %d windows", text, err, len(e.term.Windows()))
	}
}

func TestReq002TUIRestoreFailureIsAnError(t *testing.T) {
	e := newReopenEnv(t)
	e.flag(t, "good", e.repo, "id-good")
	e.flag(t, "lost", "/work/nowhere", "id-lost")
	_, err := (tuiBackend{}).Restore()
	if err == nil || !strings.Contains(err.Error(), "Reopened good; Not reopened lost: no project for /work/nowhere") {
		t.Fatalf("err %v", err)
	}
}
