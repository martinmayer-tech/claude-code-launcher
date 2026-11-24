package lifecycle

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

const testID = "0123456789abcdef"

// updRig wires a job rig, a fake process runner, and an updater.
type updRig struct {
	*rig
	run      *fakeRunner
	rec      *orderReopener
	upd      *Updater
	versions []string
	brewOut  string
	upgrade  func(ctx context.Context) (string, error)
	list     string
}

func newUpdRig(t *testing.T, entries ...registry.Entry) *updRig {
	t.Helper()
	u := &updRig{rig: newRig(t, entries...), run: &fakeRunner{}, versions: []string{"2.0.0 (Claude Code)", "2.1.0 (Claude Code)"}}
	u.list = "git\nclaude-code@latest\n"
	u.upgrade = func(context.Context) (string, error) { return "==> upgraded", nil }
	u.run.fn = func(ctx context.Context, c Cmd) (string, error) {
		switch {
		case c.Path == "/opt/homebrew/bin/brew" && len(c.Args) > 0 && c.Args[0] == "list":
			return u.list, nil
		case c.Path == "/opt/homebrew/bin/brew" && len(c.Args) > 0 && c.Args[0] == "upgrade":
			return u.upgrade(ctx)
		case c.Path == "/usr/bin/claude":
			v := u.versions[0]
			if len(u.versions) > 1 {
				u.versions = u.versions[1:]
			}
			return v + "\n", nil
		}
		return "", errors.New("unexpected command " + c.Path)
	}
	u.rec = &orderReopener{inner: u.rs}
	u.job.Reopener = u.rec
	u.upd = &Updater{
		Job: u.job, Runner: u.run, Timeout: time.Minute, BrewPath: "/opt/homebrew/bin/brew", ClaudePath: "/usr/bin/claude", Now: fixedNow,
	}
	return u
}

func three() []registry.Entry {
	return []registry.Entry{entry("a", registry.StatusRunning, true), entry("b", registry.StatusRunning, false), entry("c", registry.StatusRunning, false)}
}

func (u *updRig) status(t *testing.T) Status {
	t.Helper()
	st, ok, err := ReadStatus(u.dir)
	if err != nil || !ok {
		t.Fatalf("status %v %v", ok, err)
	}
	return st
}

func (u *updRig) upgradeCalls() []Cmd {
	var out []Cmd
	for _, c := range u.run.calls {
		if len(c.Args) > 0 && c.Args[0] == "upgrade" {
			out = append(out, c)
		}
	}
	return out
}

func TestReq002SuccessUpgradesAndReopensEverySessionHubLast(t *testing.T) {
	u := newUpdRig(t, three()...)
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Outcome != OutcomeUpgraded || st.VersionBefore != "2.0.0 (Claude Code)" || st.VersionAfter != "2.1.0 (Claude Code)" || st.Cask != "claude-code@latest" {
		t.Fatalf("status = %+v", st)
	}
	got := u.status(t)
	if got.State != StatusDone || got.FinishedAt == nil || got.Outcome != OutcomeUpgraded || got.ID != testID || got.Kind != KindUpdate {
		t.Fatalf("file status = %+v", got)
	}
	if strings.Join(u.rec.order, ",") != "b,c,a" {
		t.Fatalf("reopen order = %v, want b,c,a", u.rec.order)
	}
	calls := u.upgradeCalls()
	if len(calls) != 1 || strings.Join(calls[0].Args, " ") != "upgrade --cask claude-code@latest" || strings.Join(calls[0].Env, " ") != "HOMEBREW_NO_AUTO_UPDATE=1" {
		t.Fatalf("upgrade calls = %+v", calls)
	}
}

func TestReq002FailureStillReopensEverySession(t *testing.T) {
	u := newUpdRig(t, three()...)
	u.upgrade = func(context.Context) (string, error) {
		return "Error: boom\nsee https://claude.ai/code/session_x\n", errors.New("exit status 1")
	}
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Outcome != OutcomeFailed || len(u.rec.order) != 3 {
		t.Fatalf("status %+v order %v", st, u.rec.order)
	}
	b, _ := os.ReadFile(filepath.Join(u.dir, updateFile))
	if strings.Contains(strings.ToLower(string(b)), "http") || !strings.Contains(string(b), "boom") {
		t.Fatalf("status file = %s", b)
	}
}

func TestReq002TimeoutStopsTheUpgradeAndReopens(t *testing.T) {
	u := newUpdRig(t, three()...)
	u.upd.Timeout = 30 * time.Millisecond
	u.upgrade = func(ctx context.Context) (string, error) {
		<-ctx.Done()
		return "partial output", ctx.Err()
	}
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Outcome != OutcomeTimeout || len(u.rec.order) != 3 {
		t.Fatalf("status %+v order %v", st, u.rec.order)
	}
}

func TestReq002NoCaskSkipsTheUpgrade(t *testing.T) {
	u := newUpdRig(t, three()...)
	u.list = "git\nwget\n"
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Outcome != OutcomeNotInstalled || len(u.upgradeCalls()) != 0 || len(u.rec.order) != 3 {
		t.Fatalf("status %+v upgrades %v order %v", st, u.upgradeCalls(), u.rec.order)
	}
}

func TestReq002MissingBrewAndFailedListReportNotInstalled(t *testing.T) {
	u := newUpdRig(t, three()...)
	u.upd.BrewPath = ""
	u.upd.Exists = func(string) bool { return false }
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil || st.Outcome != OutcomeNotInstalled || !strings.Contains(st.Detail, "brew") {
		t.Fatalf("status %+v err %v", st, err)
	}
	u = newUpdRig(t, three()...)
	u.run.fn = func(_ context.Context, c Cmd) (string, error) {
		if len(c.Args) > 0 && c.Args[0] == "list" {
			return "", errors.New("list failed")
		}
		return "1.0", nil
	}
	st, err = u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil || st.Outcome != OutcomeNotInstalled || len(u.rec.order) != 3 {
		t.Fatalf("status %+v err %v", st, err)
	}
}

func TestReq002SameVersionReportsUnchanged(t *testing.T) {
	u := newUpdRig(t, three()...)
	u.versions = []string{"2.0.0"}
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil || st.Outcome != OutcomeUnchanged {
		t.Fatalf("status %+v err %v", st, err)
	}
}

func TestReq002RestartSkipsBrewAndReopens(t *testing.T) {
	u := newUpdRig(t, three()...)
	st, err := u.upd.Run(context.Background(), KindRestart, testID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Outcome != OutcomeRestarted || st.VersionBefore != st.VersionAfter || len(u.rec.order) != 3 {
		t.Fatalf("status %+v order %v", st, u.rec.order)
	}
	for _, c := range u.run.calls {
		if strings.Contains(c.Path, "brew") {
			t.Fatalf("restart ran brew: %+v", c)
		}
	}
}

func TestReq002UnreadableClaudeVersionDoesNotStopTheJob(t *testing.T) {
	u := newUpdRig(t, three()...)
	u.upd.ClaudePath = ""
	u.upd.LookPath = func(string) (string, error) { return "", errors.New("not found") }
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if err != nil || st.VersionBefore != "" || st.Outcome != OutcomeUnchanged {
		t.Fatalf("status %+v err %v", st, err)
	}
}

func TestReq002OpenJobAbortsWithoutReopening(t *testing.T) {
	u := newUpdRig(t, three()...)
	if err := u.job.store().save(&File{Phase: PhaseClosed, Sessions: []Session{{Name: "z", RepoPath: "/repos/z", SessionID: "id-z", State: StateClosed}}}); err != nil {
		t.Fatal(err)
	}
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if !errors.Is(err, ErrJobOpen) {
		t.Fatalf("err = %v, want ErrJobOpen", err)
	}
	if st.Outcome != OutcomeFailed || len(u.rec.order) != 0 || len(u.upgradeCalls()) != 0 {
		t.Fatalf("status %+v order %v", st, u.rec.order)
	}
	if got := u.status(t); got.State != StatusDone || got.Outcome != OutcomeFailed {
		t.Fatalf("file status = %+v", got)
	}
}

func TestReq002FailedReopenReportsAnError(t *testing.T) {
	u := newUpdRig(t, three()...)
	u.rs.fail["a"] = errors.New("no window")
	st, err := u.upd.Run(context.Background(), KindUpdate, testID)
	if !errors.Is(err, ErrSessionsOpen) {
		t.Fatalf("err = %v, want ErrSessionsOpen", err)
	}
	if st.State != StatusDone || !strings.Contains(st.Detail, "1 ") {
		t.Fatalf("status %+v", st)
	}
}

func TestReq002DefaultsReadTheSystem(t *testing.T) {
	u := &Updater{Job: &Job{}}
	if u.timeout() != 10*time.Minute || u.now() == nil || u.runner() == nil {
		t.Fatal("defaults are wrong")
	}
	if u.brewPath() != findBrew(fileExists) {
		t.Fatal("brew default differs")
	}
	_ = u.claudePath()
}

func TestReq001LogWritesStepLines(t *testing.T) {
	u := newUpdRig(t, three()...)
	var sb strings.Builder
	u.upd.Log = &sb
	if _, err := u.upd.Run(context.Background(), KindUpdate, testID); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sb.String(), "upgrade") || strings.Contains(sb.String(), "http") {
		t.Fatalf("log = %q", sb.String())
	}
}
