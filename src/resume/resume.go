package resume

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// Errors that callers test with errors.Is.
var (
	// ErrInvalidID marks a session id that fails the id pattern.
	ErrInvalidID = errors.New("invalid session id")
	// ErrNoSession marks an id that matches no past session of the repo.
	ErrNoSession = errors.New("no such session")
	// ErrAmbiguous marks an id prefix that matches more than one session.
	ErrAmbiguous = errors.New("ambiguous session id")
	// ErrSessionOpen marks a session that still runs.
	ErrSessionOpen = errors.New("session is still open")
	// ErrNameInUse marks a name that another open session holds.
	ErrNameInUse = errors.New("session name is in use")
	// ErrResumeFailed marks a session that exited within the watch time on both attempts.
	ErrResumeFailed = errors.New("resume failed: the session exited within 10 seconds")
)

const (
	watchSeconds = 10
	watchStep    = time.Second
	// fallbackSettings turns Remote Control on through settings.
	fallbackSettings = `{"remoteControlAtStartup":true}`
)

// FindSession picks the session whose id equals idOrPrefix, or the only
// session whose id starts with it.
func FindSession(sessions []Session, idOrPrefix string) (Session, error) {
	if !idPattern.MatchString(idOrPrefix) {
		return Session{}, fmt.Errorf("%w: %q must use letters, digits, and hyphens, 1 to 64 characters", ErrInvalidID, idOrPrefix)
	}
	var matches []string
	var found Session
	for _, s := range sessions {
		if s.ID == idOrPrefix {
			return s, nil
		}
		if strings.HasPrefix(s.ID, idOrPrefix) {
			matches = append(matches, s.ID)
			found = s
		}
	}
	switch len(matches) {
	case 0:
		return Session{}, fmt.Errorf("%w: %s", ErrNoSession, idOrPrefix)
	case 1:
		return found, nil
	}
	return Session{}, fmt.Errorf("%w: %s matches %s", ErrAmbiguous, idOrPrefix, strings.Join(matches, ", "))
}

// Request asks for one session to reopen.
type Request struct {
	// Repo is the folder that the session ran in.
	Repo string
	// Session is the session to reopen.
	Session Session
	// Name names the window and the registry entry. It defaults to the base name of Repo.
	Name string
	// RemoteControl turns Remote Control on for the session. It defaults to off.
	RemoteControl bool
}

// Result describes a session that is running again.
type Result struct {
	Name      string
	SessionID string
	Window    terminal.Window
	// Fallback is true when the --settings retry started the session. It is
	// always false when Remote Control is off.
	Fallback bool
}

// Resumer reopens sessions. Every field except Sleep is required.
type Resumer struct {
	Terminal terminal.Terminal
	Registry *registry.Registry
	Procs    Processes
	// Sleep waits between checks. It defaults to time.Sleep.
	Sleep func(time.Duration)
}

func (r *Resumer) sleep() func(time.Duration) {
	if r.Sleep == nil {
		return time.Sleep
	}
	return r.Sleep
}

// Resume reopens a session in a new window. It turns Remote Control on only
// when the request asks for it. It refuses
// a session that is open. With Remote Control on, it retries once with --settings
// when claude exits within 10 seconds, and it writes a registry entry only after a window stays up.
func (r *Resumer) Resume(ctx context.Context, req Request) (Result, error) {
	name := req.Name
	if name == "" {
		name = filepath.Base(req.Repo)
	}
	id := req.Session.ID
	if !idPattern.MatchString(id) {
		return Result{}, fmt.Errorf("%w: %q", ErrInvalidID, id)
	}
	entries, err := r.Registry.List()
	if err != nil {
		return Result{}, err
	}
	if err := r.checkOpen(id, name, entries); err != nil {
		return Result{}, err
	}
	for attempt, fallback := range []bool{false, true} {
		win, ok, err := r.launch(ctx, req, name, fallback)
		if err != nil {
			return Result{}, err
		}
		if !ok {
			r.closeQuietly(ctx, win)
			if attempt == 1 {
				return Result{}, ErrResumeFailed
			}
			continue
		}
		if err := r.record(name, req, win, hasName(entries, name)); err != nil {
			r.closeQuietly(ctx, win)
			return Result{}, err
		}
		if err := r.clearRestartFlags(id, name, entries); err != nil {
			return Result{}, err
		}
		return Result{Name: name, SessionID: id, Window: win, Fallback: fallback && req.RemoteControl}, nil
	}
	return Result{}, ErrResumeFailed // unreachable: the second attempt returns above
}

// clearRestartFlags drops the restart flag of every other entry that holds the
// session, so a later restore does not open it again.
func (r *Resumer) clearRestartFlags(id, name string, entries []registry.Entry) error {
	for _, e := range entries {
		if e.Name == name || e.SessionID != id || !e.EndedAtRestart {
			continue
		}
		err := r.Registry.Update(e.Name, func(x *registry.Entry) { x.EndedAtRestart = false })
		if err != nil && !errors.Is(err, registry.ErrNotFound) {
			return err
		}
	}
	return nil
}

func hasName(entries []registry.Entry, name string) bool {
	for _, e := range entries {
		if e.Name == name {
			return true
		}
	}
	return false
}

// checkOpen refuses a session that runs, and a name that another session holds.
func (r *Resumer) checkOpen(id, name string, entries []registry.Entry) error {
	all, err := r.Procs.All()
	if err != nil {
		return err
	}
	for _, c := range all {
		if mentionsSession(strings.Fields(c), id) {
			return fmt.Errorf("%w: a claude process runs session %s", ErrSessionOpen, id)
		}
	}
	for _, e := range entries {
		// A reboot reuses tty names, so the tty of an exited entry may now run
		// another session. The check above covers this session by its id.
		if e.Status == registry.StatusExited || e.TTY == "" || (e.SessionID != id && e.Name != name) {
			continue
		}
		cmds, err := r.Procs.OnTTY(e.TTY)
		if err != nil {
			return err
		}
		if !anyClaude(cmds) {
			continue
		}
		if e.SessionID == id {
			return fmt.Errorf("%w: entry %s runs it on %s", ErrSessionOpen, e.Name, e.TTY)
		}
		return fmt.Errorf("%w: %s runs another session on %s. Pass --name", ErrNameInUse, e.Name, e.TTY)
	}
	return nil
}

// launch opens one window and watches it for 10 seconds. It reports false
// when claude never ran, or ran and then exited, within that time.
func (r *Resumer) launch(ctx context.Context, req Request, name string, fallback bool) (terminal.Window, bool, error) {
	args := []string{"--resume", req.Session.ID, "--name", name}
	if req.RemoteControl {
		args = append(args, "--remote-control", name)
		if fallback {
			args = append(args, "--settings", fallbackSettings)
		}
	}
	win, err := r.Terminal.Open(ctx, terminal.OpenRequest{Name: name, Dir: req.Repo, Command: "claude", Args: args})
	if err != nil {
		return terminal.Window{}, false, err
	}
	seen := false
	for range watchSeconds {
		if err := ctx.Err(); err != nil {
			r.closeQuietly(ctx, win)
			return terminal.Window{}, false, err
		}
		r.sleep()(watchStep)
		cmds, err := r.Procs.OnTTY(win.TTY)
		if err != nil {
			r.closeQuietly(ctx, win)
			return terminal.Window{}, false, err
		}
		if anyClaude(cmds) {
			seen = true
		} else if seen {
			return win, false, nil
		}
	}
	return win, seen, nil
}

// closeQuietly closes a window and ignores the result. A window that the
// person already closed is not a failure.
func (r *Resumer) closeQuietly(ctx context.Context, win terminal.Window) {
	_ = r.Terminal.Close(context.WithoutCancel(ctx), win)
}

func (r *Resumer) record(name string, req Request, win terminal.Window, exists bool) error {
	fill := func(e *registry.Entry) {
		e.RepoPath = req.Repo
		e.SessionID = req.Session.ID
		e.WindowID = win.ID
		e.TTY = win.TTY
		e.Status = registry.StatusRunning
		e.RemoteControl = req.RemoteControl
	}
	if exists {
		return r.Registry.Update(name, fill)
	}
	e := registry.Entry{Name: name}
	fill(&e)
	return r.Registry.Add(e)
}
