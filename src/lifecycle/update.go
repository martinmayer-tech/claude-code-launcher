package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

// ErrSessionsOpen marks a job that ended with a session still closed or failed.
var ErrSessionsOpen = errors.New("lifecycle: some sessions did not reopen. Run ccl restore")

// upgradeTimeout is the limit for brew upgrade.
const upgradeTimeout = 10 * time.Minute

// Updater runs an update or a restart: it snapshots every session including
// the hub, upgrades Claude Code for an update, and restores every session.
type Updater struct {
	Job    *Job
	Runner Runner
	// Timeout limits the upgrade. It defaults to ten minutes.
	Timeout time.Duration
	// BrewPath and ClaudePath default to a search of the usual places.
	BrewPath, ClaudePath string
	// Exists and LookPath replace the file check and the PATH search. Tests set them.
	Exists   func(string) bool
	LookPath func(string) (string, error)
	Now      func() time.Time
	// Log receives one line for each step. It never receives process output.
	Log io.Writer
}

func (u *Updater) timeout() time.Duration {
	if u.Timeout <= 0 {
		return upgradeTimeout
	}
	return u.Timeout
}

func (u *Updater) now() func() time.Time {
	if u.Now == nil {
		return time.Now
	}
	return u.Now
}

func (u *Updater) runner() Runner {
	if u.Runner == nil {
		return ExecRunner{}
	}
	return u.Runner
}

func (u *Updater) brewPath() string {
	if u.BrewPath == "" {
		exists := u.Exists
		if exists == nil {
			exists = fileExists
		}
		return findBrew(exists)
	}
	return u.BrewPath
}

func (u *Updater) claudePath() string {
	if u.ClaudePath == "" {
		look := u.LookPath
		if look == nil {
			look = exec.LookPath
		}
		p, err := look("claude")
		if err != nil {
			return ""
		}
		return p
	}
	return u.ClaudePath
}

func (u *Updater) logf(format string, a ...any) {
	if u.Log != nil {
		_, _ = fmt.Fprintf(u.Log, format+"\n", a...)
	}
}

// Run does the whole job and writes update.json before the first step and
// after the last. A failed upgrade never stops the restore. It returns an
// error when the job could not start or when a session did not reopen.
func (u *Updater) Run(ctx context.Context, kind Kind, id string) (Status, error) {
	dir, now := u.Job.Dir, u.now()
	st := Status{ID: id, Kind: kind, State: StatusRunning, StartedAt: now().UTC()}
	if err := writeStatus(dir, now, &st); err != nil {
		return st, err
	}
	u.logf("start %s job %s", kind, id)
	st.VersionBefore = u.version(ctx)
	u.Job.IncludeHub = true
	rep, err := u.Job.Snapshot(ctx)
	u.logf("snapshot: %d sessions", len(rep.Sessions))
	if errors.Is(err, ErrJobOpen) || errors.Is(err, ErrLocked) {
		return u.finish(&st, OutcomeFailed, err.Error(), err)
	}
	var snapErr error
	if err != nil {
		snapErr = err
		st.Detail = "snapshot: " + scrub(err.Error())
	}
	if kind == KindUpdate {
		u.upgrade(ctx, &st)
	} else {
		st.Outcome, st.VersionAfter = OutcomeRestarted, st.VersionBefore
	}
	rep, err = u.Job.Restore(ctx)
	if err != nil {
		return u.finish(&st, st.Outcome, join(st.Detail, "restore: "+scrub(err.Error())), err)
	}
	left := 0
	for _, s := range rep.Sessions {
		switch s.State {
		case StatePending, StateClosed, StateReopenFailed:
			left++
		}
	}
	u.logf("restore: %d sessions reopened, %d still open", rep.Count(StateReopened), left)
	detail := join(st.Detail, fmt.Sprintf("%d sessions reopened, %d still open", rep.Count(StateReopened), left))
	switch {
	case left > 0:
		return u.finish(&st, st.Outcome, detail, ErrSessionsOpen)
	case snapErr != nil:
		return u.finish(&st, st.Outcome, detail, snapErr)
	}
	return u.finish(&st, st.Outcome, detail, nil)
}

func join(a, b string) string {
	if a == "" {
		return b
	}
	return a + ". " + b
}

func (u *Updater) finish(st *Status, o Outcome, detail string, err error) (Status, error) {
	st.State, st.Outcome, st.Detail = StatusDone, o, scrub(detail)
	if werr := writeStatus(u.Job.Dir, u.now(), st); werr != nil && err == nil {
		err = werr
	}
	return *st, err
}

// version runs claude --version and returns the cleaned first line, or an
// empty string when the call fails.
func (u *Updater) version(ctx context.Context) string {
	path := u.claudePath()
	if path == "" {
		return ""
	}
	out, err := u.runner().Run(ctx, Cmd{Path: path, Args: []string{"--version"}})
	if err != nil {
		return ""
	}
	return cleanVersion(out)
}

// upgrade finds the cask, runs brew upgrade with the timeout, and sets the
// outcome, the cask, and the second version on st.
func (u *Updater) upgrade(ctx context.Context, st *Status) {
	brew := u.brewPath()
	if brew == "" {
		st.Outcome, st.Detail = OutcomeNotInstalled, join(st.Detail, "brew not found")
		u.logf("upgrade: brew not found")
		return
	}
	list, err := u.runner().Run(ctx, Cmd{Path: brew, Args: []string{"list", "--cask"}})
	if err != nil {
		st.Outcome, st.Detail = OutcomeNotInstalled, join(st.Detail, "brew list failed: "+scrub(err.Error()))
		u.logf("upgrade: brew list failed")
		return
	}
	st.Cask = pickCask(list)
	if st.Cask == "" {
		st.Outcome, st.Detail = OutcomeNotInstalled, join(st.Detail, "no Claude Code cask found")
		u.logf("upgrade: no cask")
		return
	}
	tctx, cancel := context.WithTimeout(ctx, u.timeout())
	defer cancel()
	out, err := u.runner().Run(tctx, Cmd{Path: brew, Args: []string{"upgrade", "--cask", st.Cask}, Env: []string{"HOMEBREW_NO_AUTO_UPDATE=1"}})
	switch {
	case errors.Is(tctx.Err(), context.DeadlineExceeded):
		st.Outcome, st.Detail = OutcomeTimeout, join(st.Detail, "brew upgrade ran past "+u.timeout().String()+": "+scrub(out))
	case err != nil:
		st.Outcome, st.Detail = OutcomeFailed, join(st.Detail, "brew upgrade failed: "+scrub(out))
	}
	st.VersionAfter = u.version(ctx)
	if st.Outcome == "" {
		st.Outcome = OutcomeUnchanged
		if st.VersionAfter != st.VersionBefore {
			st.Outcome = OutcomeUpgraded
		}
	}
	u.logf("upgrade: %s", strings.TrimSpace(string(st.Outcome)))
}
