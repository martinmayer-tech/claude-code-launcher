package registry

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Window is one live Terminal window.
type Window struct {
	ID    string
	Title string
	TTY   string
}

// WindowLister reports the live Terminal windows. Step 2's adapter supplies
// the real one.
type WindowLister interface {
	Windows() ([]Window, error)
}

// ProcessLister reports the command lines of the processes on a tty.
type ProcessLister interface {
	Commands(tty string) ([]string, error)
}

// processMarker names the program that a live session runs.
const processMarker = "claude"

// psLister runs `ps -t {tty}`. A shell can outlive claude on the same tty, so
// it counts only command lines that name claude.
type psLister struct {
	run func(name string, args ...string) ([]byte, error)
}

func defaultProcessLister() ProcessLister {
	return psLister{run: func(name string, args ...string) ([]byte, error) {
		return exec.Command(name, args...).Output()
	}}
}

func (p psLister) Commands(tty string) ([]string, error) {
	name := strings.TrimPrefix(tty, "/dev/")
	if name == "" || strings.HasPrefix(name, "-") {
		return nil, fmt.Errorf("registry: invalid tty %q", tty)
	}
	out, err := p.run("ps", "-t", name, "-o", "command=")
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, nil // ps exits 1 when the tty has no process or does not exist
		}
		return nil, err
	}
	var cmds []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			cmds = append(cmds, line)
		}
	}
	return cmds, nil
}

type verdict struct {
	status Status
	tty    string
	// sessionID is the id that the entry holds after the reconcile.
	sessionID string
}

// Reconcile compares every entry with the live windows and processes, stores
// the new statuses, and returns the entries. A lister failure gives status
// unknown and no error.
func (r *Registry) Reconcile() ([]Entry, error) {
	if r.windows == nil {
		return nil, ErrNoWindowLister
	}
	entries, err := r.List()
	if err != nil {
		return nil, err
	}
	windows, werr := r.windows.Windows()
	states := r.sessionStates()
	onTTY := r.sessionsOnTTY()
	verdicts := make(map[string]verdict, len(entries))
	for _, e := range entries {
		verdicts[e.Name] = r.judge(e, windows, werr, onTTY)
		if id := verdicts[e.Name].sessionID; verdicts[e.Name].status == StatusRunning && states[id] == "waiting" && id != "" {
			v := verdicts[e.Name]
			v.status = StatusWaiting
			verdicts[e.Name] = v
		}
	}
	returnOnlyLatest(entries, verdicts)
	// The boot time is read on the first exit only. A failed read gives the
	// zero time, which is before no entry, so it marks nothing.
	bootTime := sync.OnceValue(func() time.Time {
		at, err := r.boot.BootTime()
		if err != nil {
			return time.Time{}
		}
		return at
	})
	var out []Entry
	err = r.change(func(f *file) (bool, error) {
		changed := false
		for i := range f.Sessions {
			e := &f.Sessions[i]
			v, ok := verdicts[e.Name]
			if !ok {
				continue
			}
			if e.Status == v.status && e.TTY == v.tty && e.SessionID == v.sessionID {
				continue
			}
			// A failed check says nothing new about a row that already exited.
			if v.status == StatusUnknown && e.Status == StatusExited {
				continue
			}
			if v.status.Live() || v.status == StatusWindowLost {
				e.EndedAtRestart = false
			}
			if v.status == StatusExited && (e.Status.Live() || e.Status == StatusWindowLost || e.Status == StatusUnknown) {
				e.EndedAtRestart = e.UpdatedAt.Before(bootTime())
			}
			e.Status, e.TTY, e.SessionID = v.status, v.tty, v.sessionID
			// A change to unknown keeps the time of the last real status, so a
			// later exit still compares that time with the boot.
			if v.status != StatusUnknown {
				e.UpdatedAt = r.now().UTC()
			}
			changed = true
		}
		out = append([]Entry(nil), f.Sessions...)
		return changed, nil
	})
	return out, err
}

// returnOnlyLatest keeps one live row per session id. An exited row returns
// when the live process on its tty names its own id. A row that is already
// live keeps the id. Otherwise only the exited row with the latest UpdatedAt
// returns, and the others stay exited.
func returnOnlyLatest(entries []Entry, verdicts map[string]verdict) {
	latest := map[string]Entry{}
	for _, e := range entries {
		v := verdicts[e.Name]
		if v.sessionID == "" || !v.status.Live() || (e.Status != StatusExited && !e.Status.Live()) {
			continue
		}
		best, ok := latest[v.sessionID]
		switch {
		case !ok:
			latest[v.sessionID] = e
		case best.Status.Live():
		case e.Status.Live() || e.UpdatedAt.After(best.UpdatedAt):
			latest[v.sessionID] = e
		}
	}
	for _, e := range entries {
		if best, ok := latest[e.SessionID]; ok && e.Status == StatusExited && best.Name != e.Name && verdicts[e.Name].status.Live() {
			verdicts[e.Name] = verdict{status: StatusExited, tty: e.TTY, sessionID: e.SessionID}
		}
	}
}

// sessionStates reads the Claude Code states. A failure gives none, so every
// live session stays running.
func (r *Registry) sessionStates() map[string]string {
	if r.states == nil {
		return nil
	}
	m, err := r.states.States()
	if err != nil {
		return nil
	}
	return m
}

// sessionsOnTTY lists the live session files by the tty of their process. A
// failure to read the files or probe a pid gives fewer matches, never an error.
func (r *Registry) sessionsOnTTY() map[string]External {
	if r.externals == nil || r.pids == nil {
		return nil
	}
	found, err := r.externals.Externals()
	if err != nil || len(found) == 0 {
		return nil
	}
	return r.onTTY(found)
}

func (r *Registry) judge(e Entry, windows []Window, werr error, onTTY map[string]External) verdict {
	v := verdict{status: StatusUnknown, tty: e.TTY, sessionID: e.SessionID}
	if werr != nil {
		return v
	}
	w, found := matchWindow(e, windows)
	if v.tty == "" && found {
		v.tty = w.TTY
	}
	if v.tty == "" {
		return v
	}
	cmds, err := r.procs.Commands(v.tty)
	if err != nil {
		return v
	}
	alive := false
	for _, c := range cmds {
		if runsSession(c, e.SessionID) {
			alive = true
			break
		}
	}
	// A resume inside Claude Code keeps the command line and writes a new id to
	// the session file. A live entry follows the file of the process on its tty.
	if f, ok := onTTY[strings.TrimPrefix(v.tty, "/dev/")]; ok && e.SessionID != "" && (alive || e.Status.Live() || f.SessionID == e.SessionID) {
		alive = true
		v.sessionID = f.SessionID
	}
	switch {
	case alive && found:
		v.status = StatusRunning
	case alive:
		v.status = StatusWindowLost
	default:
		v.status = StatusExited
	}
	return v
}

// runsSession reports whether a command line shows the entry's session. An
// entry with no session id counts any claude command line.
func runsSession(command, id string) bool {
	if id == "" {
		return strings.Contains(command, processMarker)
	}
	return namesSession(command, id)
}

// namesSession reports whether a command line runs claude on the session id.
// It compares whole tokens, so an id never matches one that starts like it.
func namesSession(command, id string) bool {
	tokens := strings.Fields(command)
	if !runsClaude(tokens) {
		return false
	}
	for i, tok := range tokens {
		switch {
		case tok == "--resume="+id || tok == "--session-id="+id:
			return true
		case tok == id && i > 0:
			switch tokens[i-1] {
			case "--resume", "-r", "--session-id":
				return true
			}
		}
	}
	return false
}

// runsClaude reports whether the first word names claude, or node runs a
// script whose path names it.
func runsClaude(tokens []string) bool {
	if len(tokens) == 0 {
		return false
	}
	switch filepath.Base(tokens[0]) {
	case processMarker:
		return true
	case "node":
		return len(tokens) > 1 && strings.Contains(tokens[1], processMarker)
	}
	return false
}

// matchWindow finds the window of an entry by tty, then window id, then title.
func matchWindow(e Entry, windows []Window) (Window, bool) {
	if e.TTY != "" {
		for _, w := range windows {
			if w.TTY == e.TTY {
				return w, true
			}
		}
	}
	if e.WindowID != "" {
		for _, w := range windows {
			if w.ID == e.WindowID {
				return w, true
			}
		}
	}
	for _, w := range windows {
		if e.Name != "" && strings.Contains(w.Title, e.Name) {
			return w, true
		}
	}
	return Window{}, false
}
