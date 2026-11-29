package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
)

type fakeRegistry struct {
	entries []registry.Entry
	err     error
}

func (f *fakeRegistry) Reconcile() ([]registry.Entry, error) { return f.entries, f.err }

type fakeCloser struct {
	calls []string
	fail  map[string]error
}

func (f *fakeCloser) Close(_ context.Context, name string) (sessions.CloseResult, error) {
	f.calls = append(f.calls, name)
	if err := f.fail[name]; err != nil {
		return sessions.CloseResult{}, err
	}
	return sessions.CloseResult{Name: name, Method: sessions.MethodExit}, nil
}

// fakeResumer models a machine. A session that runs refuses a second open.
type fakeResumer struct {
	running map[string]bool
	opens   map[string]int
	fail    map[string]error
}

func newResumer() *fakeResumer {
	return &fakeResumer{running: map[string]bool{}, opens: map[string]int{}, fail: map[string]error{}}
}

func (f *fakeResumer) Resume(_ context.Context, req resume.Request) (resume.Result, error) {
	id := req.Session.ID
	if f.running[id] {
		return resume.Result{}, fmt.Errorf("%w: %s", resume.ErrSessionOpen, id)
	}
	if err := f.fail[req.Name]; err != nil {
		return resume.Result{}, err
	}
	f.running[id] = true
	f.opens[id]++
	return resume.Result{Name: req.Name, SessionID: id}, nil
}

func entry(name string, status registry.Status) registry.Entry {
	return registry.Entry{Name: name, RepoPath: "/repos/" + name, SessionID: "id-" + name, Status: status}
}

type rig struct {
	job *Job
	reg *fakeRegistry
	cl  *fakeCloser
	rs  *fakeResumer
	dir string
}

func newRig(t *testing.T, entries ...registry.Entry) *rig {
	t.Helper()
	r := &rig{reg: &fakeRegistry{entries: entries}, cl: &fakeCloser{fail: map[string]error{}}, rs: newResumer(), dir: filepath.Join(t.TempDir(), "ccl")}
	for _, e := range entries {
		r.rs.running[e.SessionID] = e.Status == registry.StatusRunning
	}
	r.job = &Job{
		Dir:        r.dir,
		Registry:   r.reg,
		Closer:     r.cl,
		Reopener:   r.rs,
		Alive:      func(int) bool { return false },
		PID:        func() int { return 100 },
		Now:        func() time.Time { return time.Date(2026, 11, 24, 1, 0, 0, 0, time.UTC) },
		RepoExists: func(string) bool { return true },
	}
	// A close ends the session, as a real close does.
	r.job.Closer = closerFunc(func(ctx context.Context, name string) (sessions.CloseResult, error) {
		res, err := r.cl.Close(ctx, name)
		if err == nil {
			r.rs.running["id-"+name] = false
		}
		return res, err
	})
	return r
}

type closerFunc func(ctx context.Context, name string) (sessions.CloseResult, error)

func (f closerFunc) Close(ctx context.Context, name string) (sessions.CloseResult, error) {
	return f(ctx, name)
}

func states(rep Report) map[string]State {
	out := map[string]State{}
	for _, s := range rep.Sessions {
		out[s.Name] = s.State
	}
	return out
}

func TestReq002SnapshotRecordsEveryRunningSession(t *testing.T) {
	r := newRig(t,
		entry("api", registry.StatusRunning),
		entry("web", registry.StatusRunning),
		entry("old", registry.StatusExited),
		entry("lost", registry.StatusWindowLost),
	)
	rep, err := r.job.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Phase != PhaseClosed || len(rep.Sessions) != 2 || rep.Sessions[0].Name != "api" || rep.Sessions[1].Name != "web" || rep.Count(StateClosed) != 2 {
		t.Fatalf("report = %+v, want api and web, closed", rep)
	}
	if len(r.cl.calls) != 2 || r.cl.calls[0] != "api" || r.cl.calls[1] != "web" {
		t.Fatalf("close calls = %v, want api and web", r.cl.calls)
	}
	f, ok, err := r.job.store().load()
	if err != nil || !ok || f.Phase != PhaseClosed || f.Sessions[0].SessionID != "id-api" || f.Sessions[0].RepoPath != "/repos/api" {
		t.Fatalf("job file = %+v, ok %v, err %v", f, ok, err)
	}
}

func TestReq002CloseFailureContinues(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning), entry("b", registry.StatusRunning), entry("c", registry.StatusRunning))
	r.cl.fail["a"] = errors.New("wrong process")
	rep, err := r.job.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := states(rep)
	if got["a"] != StateCloseFailed || got["b"] != StateClosed || got["c"] != StateClosed {
		t.Fatalf("states = %v", got)
	}
	if rep.Sessions[0].Detail != "wrong process" || rep.Count(StateCloseFailed) != 1 || rep.Phase != PhaseClosed {
		t.Fatalf("report = %+v", rep)
	}
}

func TestReq002OpenJobRefusesNewSnapshot(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning))
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	r.cl.calls = nil
	if _, err := r.job.Snapshot(context.Background()); !errors.Is(err, ErrJobOpen) {
		t.Fatalf("second snapshot error = %v, want ErrJobOpen", err)
	}
	if len(r.cl.calls) != 0 {
		t.Fatalf("a refused snapshot closed %v", r.cl.calls)
	}
}

func TestReq002DoneJobGivesWayToNewSnapshot(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning))
	if _, err := r.job.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	r.reg.entries = []registry.Entry{entry("b", registry.StatusRunning)}
	rep, err := r.job.Snapshot(context.Background())
	if err != nil || len(rep.Sessions) != 1 || rep.Sessions[0].Name != "b" {
		t.Fatalf("report = %+v, err %v", rep, err)
	}
}

func TestReq002ReconcileErrorWritesNothing(t *testing.T) {
	r := newRig(t)
	r.reg.err = errors.New("no windows")
	if _, err := r.job.Snapshot(context.Background()); err == nil {
		t.Fatal("snapshot returned no error")
	}
	if _, ok, _ := r.job.store().load(); ok {
		t.Fatal("a failed snapshot wrote a job file")
	}
}

func TestReq002EmptySnapshotWritesClosedJob(t *testing.T) {
	r := newRig(t)
	rep, err := r.job.Snapshot(context.Background())
	if err != nil || rep.Phase != PhaseClosed || len(rep.Sessions) != 0 {
		t.Fatalf("report = %+v, err %v", rep, err)
	}
	rep, err = r.job.Restore(context.Background())
	if err != nil || rep.Phase != PhaseDone {
		t.Fatalf("restore = %+v, err %v", rep, err)
	}
}

func TestReq003NoJobIsIdle(t *testing.T) {
	r := newRig(t)
	rep, err := r.job.Restore(context.Background())
	if err != nil || !rep.Idle {
		t.Fatalf("report = %+v, err %v, want idle", rep, err)
	}
}

func TestReq003DoneJobIsIdleAndOpensNothing(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning))
	if _, err := r.job.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	rep, err := r.job.Restore(context.Background())
	if err != nil || !rep.Idle || r.rs.opens["id-a"] != 1 {
		t.Fatalf("report = %+v, err %v, opens %d", rep, err, r.rs.opens["id-a"])
	}
}

var errStop = errors.New("stopped")

// TestReq003StopAfterAnyPointReopensEachSessionOnce stops Run at every write
// and every call in turn, then runs Restore and counts the opens.
func TestReq003StopAfterAnyPointReopensEachSessionOnce(t *testing.T) {
	entries := []registry.Entry{entry("a", registry.StatusRunning), entry("b", registry.StatusRunning)}
	var points []string
	probe := newRig(t, entries...)
	probe.job.fault = func(p string) error { points = append(points, p); return nil }
	if _, err := probe.job.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(points) < 8 {
		t.Fatalf("only %d fault points: %v", len(points), points)
	}
	for k, point := range points {
		t.Run(fmt.Sprintf("%d-%s", k, point), func(t *testing.T) {
			r := newRig(t, entries...)
			seen := 0
			r.job.fault = func(string) error {
				if seen++; seen == k+1 {
					return errStop
				}
				return nil
			}
			if _, err := r.job.Run(context.Background()); !errors.Is(err, errStop) {
				t.Fatalf("run error = %v, want the stop", err)
			}
			r.job.fault = nil
			rep, err := r.job.Restore(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if rep.Phase != PhaseDone {
				t.Fatalf("phase = %s, want done", rep.Phase)
			}
			for _, e := range entries {
				if got := r.rs.opens[e.SessionID]; got != 1 {
					t.Fatalf("%s opened %d times, want 1", e.Name, got)
				}
				if got := states(rep)[e.Name]; got != StateReopened {
					t.Fatalf("%s state = %s, want reopened", e.Name, got)
				}
			}
		})
	}
}

func TestReq003MissingRepoSkippedAndFailedReopenRetries(t *testing.T) {
	r := newRig(t, entry("gone", registry.StatusRunning), entry("flaky", registry.StatusRunning), entry("ok", registry.StatusRunning))
	r.job.RepoExists = func(p string) bool { return p != "/repos/gone" }
	r.rs.fail["flaky"] = errors.New("exited within 10 seconds")
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	rep, err := r.job.Restore(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := states(rep)
	if got["gone"] != StateSkipped || got["flaky"] != StateReopenFailed || got["ok"] != StateReopened {
		t.Fatalf("states = %v", got)
	}
	if rep.Phase != PhaseReopening || rep.Sessions[1].Detail != "exited within 10 seconds" || rep.Sessions[0].Detail != "repo missing" {
		t.Fatalf("report = %+v", rep)
	}
	delete(r.rs.fail, "flaky")
	rep, err = r.job.Restore(context.Background())
	if err != nil || rep.Phase != PhaseDone || states(rep)["flaky"] != StateReopened {
		t.Fatalf("retry = %+v, err %v", rep, err)
	}
	if r.rs.opens["id-ok"] != 1 || r.rs.opens["id-gone"] != 0 || r.rs.opens["id-flaky"] != 1 {
		t.Fatalf("opens = %v", r.rs.opens)
	}
}

func TestReq003CloseFailedSessionIsNeverReopened(t *testing.T) {
	r := newRig(t, entry("stuck", registry.StatusRunning), entry("ok", registry.StatusRunning))
	r.cl.fail["stuck"] = errors.New("still running")
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	rep, err := r.job.Restore(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Phase != PhaseDone || states(rep)["stuck"] != StateCloseFailed || r.rs.opens["id-stuck"] != 0 {
		t.Fatalf("report = %+v, opens %v", rep, r.rs.opens)
	}
}

func TestReq003RestoreFinishesAnInterruptedClose(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning), entry("b", registry.StatusRunning))
	f := File{Phase: PhaseSnapshotted, Sessions: []Session{
		{Name: "a", RepoPath: "/repos/a", SessionID: "id-a", State: StateClosed},
		{Name: "b", RepoPath: "/repos/b", SessionID: "id-b", State: StatePending},
	}}
	if err := r.job.store().save(&f); err != nil {
		t.Fatal(err)
	}
	r.rs.running["id-a"] = false
	rep, err := r.job.Restore(context.Background())
	if err != nil || rep.Phase != PhaseDone {
		t.Fatalf("report = %+v, err %v", rep, err)
	}
	if len(r.cl.calls) != 1 || r.cl.calls[0] != "b" {
		t.Fatalf("close calls = %v, want only b", r.cl.calls)
	}
}

func TestReq001LiveLockStopsTheJob(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning))
	if _, err := r.job.store().lock(999, func(int) bool { return true }); err != nil {
		t.Fatal(err)
	}
	r.job.Alive = func(pid int) bool { return pid == 999 }
	if _, err := r.job.Snapshot(context.Background()); !errors.Is(err, ErrLocked) {
		t.Fatalf("snapshot error = %v, want ErrLocked", err)
	}
	if _, err := r.job.Restore(context.Background()); !errors.Is(err, ErrLocked) {
		t.Fatalf("restore error = %v, want ErrLocked", err)
	}
	if len(r.cl.calls) != 0 {
		t.Fatal("a locked job closed a session")
	}
}

func TestReq001JobReleasesTheLock(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning))
	if _, err := r.job.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(r.dir, lockFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lock stayed after the job: %v", err)
	}
}

func TestReq003CancelledContextStops(t *testing.T) {
	r := newRig(t, entry("a", registry.StatusRunning))
	if _, err := r.job.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.job.Restore(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("restore error = %v, want context.Canceled", err)
	}
	if r.rs.opens["id-a"] != 0 {
		t.Fatal("a cancelled restore opened a session")
	}
}

func TestReq001DefaultsReadTheSystem(t *testing.T) {
	if !defaultAlive(os.Getpid()) {
		t.Fatal("the current pid reads as not running")
	}
	if defaultAlive(0) || defaultAlive(1<<30) {
		t.Fatal("a pid that does not run reads as running")
	}
	if !defaultRepoExists(t.TempDir()) || defaultRepoExists(filepath.Join(t.TempDir(), "none")) {
		t.Fatal("defaultRepoExists is wrong")
	}
	j := &Job{Dir: t.TempDir()}
	if !j.alive()(os.Getpid()) || j.pid()() != os.Getpid() || j.now()().IsZero() || !j.repoExists()(t.TempDir()) {
		t.Fatal("zero-value Job defaults are wrong")
	}
}

func TestReq003SnapshotKeepsAWaitingSession(t *testing.T) {
	r := newRig(t,
		entry("api", registry.StatusRunning),
		entry("ask", registry.StatusWaiting),
	)
	r.rs.running["id-ask"] = true
	rep, err := r.job.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sessions) != 2 || rep.Sessions[0].Name != "api" || rep.Sessions[1].Name != "ask" {
		t.Fatalf("report = %+v, want api and ask", rep)
	}
}
