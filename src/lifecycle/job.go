package lifecycle

import (
	"context"
	"errors"
	"os"
	"syscall"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
)

// Reconciler lists the registry entries with a fresh status.
type Reconciler interface {
	Reconcile() ([]registry.Entry, error)
}

// Closer closes one session by registry name. *sessions.Closer fits.
type Closer interface {
	Close(ctx context.Context, name string) (sessions.CloseResult, error)
}

// Reopener reopens one session. *resume.Resumer fits.
type Reopener interface {
	Resume(ctx context.Context, req resume.Request) (resume.Result, error)
}

// Job runs the snapshot, close, and reopen phases. Dir, Registry, Closer, and
// Reopener are required. Every other field has a default.
type Job struct {
	// Dir is the folder that holds job.json and job.lock.
	Dir      string
	Registry Reconciler
	Closer   Closer
	Reopener Reopener
	// Alive reports whether a pid runs. It defaults to a signal 0 probe.
	Alive func(pid int) bool
	// PID returns the pid that the lock records. It defaults to os.Getpid.
	PID func() int
	// Now is the clock. It defaults to time.Now.
	Now func() time.Time
	// RepoExists reports whether a repo folder exists. It defaults to os.Stat.
	RepoExists func(path string) bool
	// IncludeHub makes Snapshot record and close the hub session too.
	IncludeHub bool

	// fault runs after each write and each call. A test returns an error to
	// stop the job at that point.
	fault func(point string) error
}

// Report describes a job after a call.
type Report struct {
	Phase    Phase
	Sessions []Session
	// Idle is true when Restore found no job to finish.
	Idle bool
}

// Count returns how many sessions hold the state.
func (r Report) Count(s State) int {
	n := 0
	for _, x := range r.Sessions {
		if x.State == s {
			n++
		}
	}
	return n
}

func (j *Job) store() store {
	return store{dir: j.Dir, now: j.now()}
}

func (j *Job) alive() func(int) bool {
	if j.Alive == nil {
		return defaultAlive
	}
	return j.Alive
}

func (j *Job) pid() func() int {
	if j.PID == nil {
		return os.Getpid
	}
	return j.PID
}

func (j *Job) now() func() time.Time {
	if j.Now == nil {
		return time.Now
	}
	return j.Now
}

func (j *Job) repoExists() func(string) bool {
	if j.RepoExists == nil {
		return defaultRepoExists
	}
	return j.RepoExists
}

// defaultAlive probes a pid with signal 0. A permission error means it runs.
func defaultAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func defaultRepoExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func (j *Job) at(point string) error {
	if j.fault == nil {
		return nil
	}
	return j.fault(point)
}

// Snapshot records every running session except the hub, unless IncludeHub is
// set. It writes the phase
// snapshotted, and closes each session. It refuses with ErrJobOpen while a job
// file holds any phase except done.
func (j *Job) Snapshot(ctx context.Context) (Report, error) {
	s := j.store()
	release, err := s.lock(j.pid()(), j.alive())
	if err != nil {
		return Report{}, err
	}
	defer release()
	return j.snapshot(ctx, s)
}

func (j *Job) snapshot(ctx context.Context, s store) (Report, error) {
	old, ok, err := s.load()
	if err != nil {
		return Report{}, err
	}
	if ok && old.Phase != PhaseDone {
		return Report{}, ErrJobOpen
	}
	entries, err := j.Registry.Reconcile()
	if err != nil {
		return Report{}, err
	}
	f := File{Phase: PhaseSnapshotted, Sessions: []Session{}}
	for _, e := range entries {
		if e.Status == registry.StatusRunning && (!e.Hub || j.IncludeHub) {
			f.Sessions = append(f.Sessions, Session{Name: e.Name, RepoPath: e.RepoPath, SessionID: e.SessionID, State: StatePending, Hub: e.Hub})
		}
	}
	if err := s.save(&f); err != nil {
		return Report{}, err
	}
	if err := j.at("snapshotted"); err != nil {
		return Report{}, err
	}
	if err := j.closePhase(ctx, s, &f); err != nil {
		return Report{}, err
	}
	return report(f), nil
}

// Restore finishes the open job. It closes any session still pending, then
// reopens each closed session. With no open job it returns an idle report.
func (j *Job) Restore(ctx context.Context) (Report, error) {
	s := j.store()
	release, err := s.lock(j.pid()(), j.alive())
	if err != nil {
		return Report{}, err
	}
	defer release()
	return j.restore(ctx, s)
}

func (j *Job) restore(ctx context.Context, s store) (Report, error) {
	f, ok, err := s.load()
	if err != nil {
		return Report{}, err
	}
	if !ok || f.Phase == PhaseDone {
		return Report{Phase: PhaseDone, Sessions: f.Sessions, Idle: true}, nil
	}
	if f.Phase == PhaseSnapshotted {
		if err := j.closePhase(ctx, s, &f); err != nil {
			return Report{}, err
		}
	}
	if err := j.reopenPhase(ctx, s, &f); err != nil {
		return Report{}, err
	}
	return report(f), nil
}

// Run takes a snapshot, then restores, under one lock.
func (j *Job) Run(ctx context.Context) (Report, error) {
	s := j.store()
	release, err := s.lock(j.pid()(), j.alive())
	if err != nil {
		return Report{}, err
	}
	defer release()
	if _, err := j.snapshot(ctx, s); err != nil {
		return Report{}, err
	}
	return j.restore(ctx, s)
}

func report(f File) Report {
	return Report{Phase: f.Phase, Sessions: f.Sessions}
}

// closePhase closes each pending session, then writes the phase closed.
func (j *Job) closePhase(ctx context.Context, s store, f *File) error {
	for i := range f.Sessions {
		sess := &f.Sessions[i]
		if sess.State != StatePending {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := j.Closer.Close(ctx, sess.Name); err != nil {
			sess.State, sess.Detail = StateCloseFailed, err.Error()
		} else {
			sess.State = StateClosed
		}
		if err := j.at("close:" + sess.Name); err != nil {
			return err
		}
		if err := s.save(f); err != nil {
			return err
		}
	}
	f.Phase = PhaseClosed
	if err := s.save(f); err != nil {
		return err
	}
	return j.at("closed")
}

// reopenPhase reopens each closed session, then writes done when none remains.
func (j *Job) reopenPhase(ctx context.Context, s store, f *File) error {
	if f.Phase != PhaseReopening {
		f.Phase = PhaseReopening
		if err := s.save(f); err != nil {
			return err
		}
		if err := j.at("reopening"); err != nil {
			return err
		}
	}
	// Every session that is not the hub reopens first, then the hub.
	for _, hub := range []bool{false, true} {
		for i := range f.Sessions {
			sess := &f.Sessions[i]
			if sess.Hub != hub || (sess.State != StateClosed && sess.State != StateReopenFailed) {
				continue
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := j.reopen(ctx, sess); err != nil {
				return err
			}
			if err := s.save(f); err != nil {
				return err
			}
		}
	}
	if open(f) {
		return nil
	}
	f.Phase = PhaseDone
	if err := s.save(f); err != nil {
		return err
	}
	return j.at("done")
}

// reopen runs one session through the resume call and sets its state. The hub
// reopens with Remote Control on. The caller sets it for any other session. It
// returns an error only for an injected stop.
func (j *Job) reopen(ctx context.Context, sess *Session) error {
	sess.Detail = ""
	if !j.repoExists()(sess.RepoPath) {
		sess.State, sess.Detail = StateSkipped, "repo missing"
		return nil
	}
	_, err := j.Reopener.Resume(ctx, resume.Request{Repo: sess.RepoPath, Session: resume.Session{ID: sess.SessionID}, Name: sess.Name, RemoteControl: sess.Hub})
	switch {
	case err == nil, errors.Is(err, resume.ErrSessionOpen):
		sess.State = StateReopened
	default:
		sess.State, sess.Detail = StateReopenFailed, err.Error()
	}
	// A stop here leaves the state closed. The next run calls Resume again, and
	// ErrSessionOpen then records the reopen.
	return j.at("reopen:" + sess.Name)
}

// open reports whether a session still needs the job.
func open(f *File) bool {
	for _, s := range f.Sessions {
		switch s.State {
		case StatePending, StateClosed, StateReopenFailed:
			return true
		}
	}
	return false
}
