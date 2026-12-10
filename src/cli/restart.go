package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
)

// restoreSessions finishes the open snapshot job. With no open job, it reopens
// the sessions that a restart ended, under the job lock, and returns one result
// for each of them.
func restoreSessions(ctx context.Context) (lifecycle.Report, []lifecycle.Session, error) {
	job, err := newJob()
	if err != nil {
		return lifecycle.Report{}, nil, err
	}
	rep, err := job.Restore(ctx)
	if err != nil || !rep.Idle {
		return rep, nil, err
	}
	var ended []lifecycle.Session
	err = job.Exclusive(func() error {
		ended, err = reopenEnded(ctx)
		return err
	})
	return rep, ended, err
}

// reopenEnded resumes each entry that holds the restart flag.
func reopenEnded(ctx context.Context) ([]lifecycle.Session, error) {
	reg, err := newLister()
	if err != nil {
		return nil, err
	}
	entries, err := reg.Reconcile()
	if err != nil {
		return nil, err
	}
	var out []lifecycle.Session
	for _, e := range entries {
		if !e.EndedAtRestart {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		s := lifecycle.Session{Name: e.Name, RepoPath: e.RepoPath, SessionID: e.SessionID, State: lifecycle.StateReopened}
		if err := reopenEntry(ctx, reg, e); err != nil {
			s.State, s.Detail = lifecycle.StateReopenFailed, err.Error()
		}
		out = append(out, s)
	}
	return out, nil
}

// reopenEntry resumes one entry in the project of its folder. A session that
// already runs only loses the flag.
func reopenEntry(ctx context.Context, reg *registry.Registry, e registry.Entry) error {
	if e.SessionID == "" {
		return errors.New("no session id")
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	p, ok, err := store.ByPath(e.RepoPath)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no project for %s", e.RepoPath)
	}
	repo, err := resolveRepo(p.Name)
	if err != nil {
		return err
	}
	r, err := newResumer()
	if err != nil {
		return err
	}
	_, err = r.Resume(ctx, resume.Request{Repo: repo, Session: resume.Session{ID: e.SessionID}, Name: e.Name, RemoteControl: p.RemoteControl})
	if errors.Is(err, resume.ErrSessionOpen) {
		return reg.Update(e.Name, func(x *registry.Entry) { x.EndedAtRestart = false })
	}
	return err
}

// endedResult returns one line for each result, and whether any reopen failed.
func endedResult(ended []lifecycle.Session) (string, bool) {
	lines := make([]string, len(ended))
	failed := false
	for i, s := range ended {
		lines[i] = "Reopened " + s.Name
		if s.State != lifecycle.StateReopened {
			lines[i] = fmt.Sprintf("Not reopened %s: %s", s.Name, s.Detail)
			failed = true
		}
	}
	return strings.Join(lines, "\n"), failed
}
