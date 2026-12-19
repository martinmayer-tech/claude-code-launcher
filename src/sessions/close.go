package sessions

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// Errors that callers test with errors.Is.
var (
	// ErrWrongProcess marks a tty that does not run the expected session.
	ErrWrongProcess = errors.New("the tty does not run this session")
	// ErrStillRunning marks a session that outlived SIGTERM.
	ErrStillRunning = errors.New("the session is still running")
)

// Close methods report how the session ended.
const (
	// MethodExit means the session ended after /exit.
	MethodExit = "exit"
	// MethodSigterm means the session ended after SIGTERM.
	MethodSigterm = "sigterm"
	// MethodEnded means the session had already ended.
	MethodEnded = "ended"
)

// The close timeline. Each wait runs on the injected clock.
const (
	// ExitWait is how long the close waits after /exit before it sends SIGTERM.
	ExitWait = 15 * time.Second
	// TermWait is how long the close waits after SIGTERM.
	TermWait = 10 * time.Second
	// PollEvery is the gap between process reads.
	PollEvery = 500 * time.Millisecond
)

// Console is the terminal that a Closer drives.
type Console interface {
	terminal.Terminal
	terminal.Lister
	terminal.Sender
}

// Closer closes sessions. Terminal and Registry are required.
type Closer struct {
	Terminal Console
	Registry *registry.Registry
	// Procs reads the processes on a tty. It defaults to NewProcesses.
	Procs Processes
	// Signal sends SIGTERM. It defaults to OSSignaler.
	Signal Signaler
	// Clock drives every wait. It defaults to the system clock.
	Clock Clock
}

// CloseResult describes one closed session.
type CloseResult struct {
	Name      string
	SessionID string
	// Method is MethodExit, MethodSigterm, or MethodEnded.
	Method string
}

// Close ends one session by registry name. It reads the processes on the
// entry's tty and refuses unless a claude process names the session id, or the
// tty holds only shells. It then types /exit, waits, sends SIGTERM, waits, closes
// the window, and marks the entry exited. The entry keeps its session id.
func (c *Closer) Close(ctx context.Context, name string) (CloseResult, error) {
	entry, err := c.entry(name)
	if err != nil {
		return CloseResult{}, err
	}
	res := CloseResult{Name: entry.Name, SessionID: entry.SessionID, Method: MethodEnded}
	if entry.TTY == "" {
		return res, fmt.Errorf("%w: %q has no recorded tty", ErrWrongProcess, name)
	}
	matches, err := c.verify(entry)
	if err != nil {
		return res, err
	}
	windows, err := c.Terminal.List(ctx)
	if err != nil {
		return res, err
	}
	win, haveWindow := findWindow(entry, windows)
	if len(matches) > 0 {
		if res.Method, err = c.stop(ctx, entry, win, haveWindow); err != nil {
			return res, err
		}
	}
	if haveWindow {
		if err := c.Terminal.Close(context.WithoutCancel(ctx), win); err != nil && !errors.Is(err, terminal.ErrWindowNotFound) {
			return res, err
		}
	}
	err = c.Registry.Update(name, func(e *registry.Entry) { e.Status = registry.StatusExited })
	return res, err
}

// stop runs the /exit and SIGTERM steps and returns the method that worked.
func (c *Closer) stop(ctx context.Context, e registry.Entry, win terminal.Window, haveWindow bool) (string, error) {
	if haveWindow {
		if err := c.Terminal.Send(ctx, win, "/exit"); err != nil {
			return "", err
		}
		gone, err := c.waitGone(e, ExitWait)
		if err != nil || gone {
			return MethodExit, err
		}
	}
	matches, err := c.matching(e)
	if err != nil {
		return "", err
	}
	for _, p := range matches {
		if err := c.signal().Term(p.PID); err != nil {
			return "", fmt.Errorf("signal pid %d: %w", p.PID, err)
		}
	}
	gone, err := c.waitGone(e, TermWait)
	if err != nil {
		return "", err
	}
	if !gone {
		return "", fmt.Errorf("%w: %q after SIGTERM", ErrStillRunning, e.Name)
	}
	return MethodSigterm, nil
}

// waitGone polls until no process names the session, or until limit passes.
func (c *Closer) waitGone(e registry.Entry, limit time.Duration) (bool, error) {
	clock := c.clock()
	deadline := clock.Now().Add(limit)
	for {
		matches, err := c.matching(e)
		if err != nil {
			return false, err
		}
		if len(matches) == 0 {
			return true, nil
		}
		if !clock.Now().Before(deadline) {
			return false, nil
		}
		clock.Sleep(PollEvery)
	}
}

// matching returns the claude processes that name the entry's session id.
func (c *Closer) matching(e registry.Entry) ([]Process, error) {
	procs, err := c.procs().OnTTY(e.TTY)
	if err != nil {
		return nil, err
	}
	return sessionProcs(procs, e.SessionID), nil
}

// sessionProcs picks the processes that name the session id.
func sessionProcs(procs []Process, id string) []Process {
	var matches []Process
	for _, p := range procs {
		if namesSession(p.Command, id) {
			matches = append(matches, p)
		}
	}
	return matches
}

// verify is the tty check. It returns the claude processes that name the
// session id. A claude process of another session, or any other program that is
// not a shell, refuses the close with ErrWrongProcess when no process names the
// session. A tty that holds only shells returns no process and no error.
func (c *Closer) verify(e registry.Entry) ([]Process, error) {
	procs, err := c.procs().OnTTY(e.TTY)
	if err != nil {
		return nil, err
	}
	if matches := sessionProcs(procs, e.SessionID); len(matches) > 0 {
		return matches, nil
	}
	for _, p := range procs {
		if !isShell(p.Command) {
			return nil, fmt.Errorf("%w: %q runs another program on %s", ErrWrongProcess, e.Name, e.TTY)
		}
	}
	return nil, nil
}

func (c *Closer) entry(name string) (registry.Entry, error) {
	list, err := c.Registry.List()
	if err != nil {
		return registry.Entry{}, err
	}
	for _, e := range list {
		if e.Name == name {
			return e, nil
		}
	}
	return registry.Entry{}, fmt.Errorf("%w: %q", registry.ErrNotFound, name)
}

// findWindow finds the window of an entry by tty, then by window id. A window
// id match counts only when the title names the session. An exited entry skips
// the tty match, because macOS reuses a tty name after a reboot and a new shell
// window can hold the old one.
func findWindow(e registry.Entry, windows []terminal.Window) (terminal.Window, bool) {
	if e.Status != registry.StatusExited {
		for _, w := range windows {
			if w.TTY == e.TTY {
				return w, true
			}
		}
	}
	for _, w := range windows {
		if w.ID == e.WindowID && strings.HasPrefix(w.Title, "ccl:"+e.Name+":") {
			return w, true
		}
	}
	return terminal.Window{}, false
}

func (c *Closer) procs() Processes {
	if c.Procs == nil {
		return NewProcesses()
	}
	return c.Procs
}

func (c *Closer) signal() Signaler {
	if c.Signal == nil {
		return OSSignaler{}
	}
	return c.Signal
}

func (c *Closer) clock() Clock {
	if c.Clock == nil {
		return realClock{}
	}
	return c.Clock
}

// AllResult is the outcome for one entry of CloseAll.
type AllResult struct {
	Name string
	// Skipped is "exited" when CloseAll left the entry alone.
	Skipped string
	// Result is set when the close succeeded.
	Result CloseResult
	// Err is the close failure, or nil.
	Err error
}

// CloseAll closes every entry in name order. It skips any entry
// that already reads exited. A failure does not stop the run.
func (c *Closer) CloseAll(ctx context.Context) ([]AllResult, error) {
	entries, err := c.Registry.List()
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	results := make([]AllResult, 0, len(entries))
	for _, e := range entries {
		r := AllResult{Name: e.Name}
		if e.Status == registry.StatusExited {
			r.Skipped = "exited"
		} else {
			r.Result, r.Err = c.Close(ctx, e.Name)
		}
		results = append(results, r)
	}
	return results, nil
}

// AnyFailed reports whether any result holds an error.
func AnyFailed(results []AllResult) bool {
	for _, r := range results {
		if r.Err != nil {
			return true
		}
	}
	return false
}
