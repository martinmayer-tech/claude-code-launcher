package registry

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// External is one live Claude Code session that ccl did not open. It holds the
// five fields that ccl reads from the session file and no other.
type External struct {
	PID       int
	SessionID string
	CWD       string
	Status    Status
	// StatusUpdatedAt is zero when the file gives no usable time.
	StatusUpdatedAt time.Time
}

// maxStatusMillis is the end of the year 9999. JSON cannot hold a later time.
const maxStatusMillis = 253402214400000

// ExternalSource lists the live sessions that Claude Code reports. The
// registry only reads it.
type ExternalSource interface {
	Externals() ([]External, error)
}

// fileExternals reads ~/.claude/sessions/{pid}.json. It decodes only pid,
// sessionId, cwd, status, and statusUpdatedAt, so no other field of those files
// reaches ccl.
type fileExternals struct {
	dir   string
	alive func(pid int) bool
}

// ClaudeExternals returns a source over the session files in dir. A nil alive
// uses a signal-0 check of the pid.
func ClaudeExternals(dir string, alive func(pid int) bool) ExternalSource {
	if alive == nil {
		alive = pidAlive
	}
	return fileExternals{dir: dir, alive: alive}
}

// DefaultExternals returns a source over ~/.claude/sessions. A missing home
// folder gives a source that reports nothing.
func DefaultExternals() ExternalSource {
	home, err := os.UserHomeDir()
	if err != nil {
		return fileExternals{}
	}
	return ClaudeExternals(filepath.Join(home, ".claude", "sessions"), nil)
}

// pidAlive reports whether a process with the pid exists. A permission error
// means the process exists and belongs to another user.
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func (f fileExternals) Externals() ([]External, error) {
	if f.dir == "" || f.alive == nil {
		return nil, nil
	}
	items, err := os.ReadDir(f.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []External
	for _, it := range items {
		if it.IsDir() || !strings.HasSuffix(it.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(f.dir, it.Name()))
		if err != nil {
			continue
		}
		var s struct {
			PID       int    `json:"pid"`
			SessionID string `json:"sessionId"`
			CWD       string `json:"cwd"`
			Status    string `json:"status"`
			// Raw, so that a non-number value does not fail the whole file.
			StatusUpdatedAt json.RawMessage `json:"statusUpdatedAt"`
		}
		if json.Unmarshal(b, &s) != nil || s.SessionID == "" || s.CWD == "" || s.PID <= 0 || !f.alive(s.PID) {
			continue
		}
		e := External{PID: s.PID, SessionID: s.SessionID, CWD: s.CWD, Status: StatusRunning}
		if s.Status == "waiting" {
			e.Status = StatusWaiting
		}
		if ms, err := strconv.ParseInt(string(s.StatusUpdatedAt), 10, 64); err == nil && ms > 0 && ms <= maxStatusMillis {
			e.StatusUpdatedAt = time.UnixMilli(ms)
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out, nil
}

// External returns the live Claude Code sessions that no live entry holds, in pid
// order. It writes nothing. A failure to read the session files gives an
// error, and the caller decides whether that matters.
func (r *Registry) External() ([]External, error) {
	if r.externals == nil {
		return nil, nil
	}
	found, err := r.externals.Externals()
	if err != nil || len(found) == 0 {
		return nil, err
	}
	entries, err := r.List()
	if err != nil {
		return nil, err
	}
	held := make(map[string]bool, len(entries))
	for _, e := range entries {
		if e.SessionID != "" && e.Status.Live() {
			held[e.SessionID] = true
		}
	}
	liveTTY := make(map[string]bool, len(entries))
	for _, e := range entries {
		if e.Status.Live() && e.TTY != "" {
			liveTTY[strings.TrimPrefix(e.TTY, "/dev/")] = true
		}
	}
	var onTTY map[string]External
	if len(liveTTY) > 0 {
		onTTY = r.onTTY(found)
	}
	var out []External
	for _, e := range found {
		if held[e.SessionID] {
			continue
		}
		if hidden(e, onTTY, liveTTY) {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// hidden reports whether the process of a session file runs on the tty of a
// live entry. That file is the current conversation of the entry, so it is
// not an external session.
func hidden(e External, onTTY map[string]External, liveTTY map[string]bool) bool {
	for tty, f := range onTTY {
		if f.PID == e.PID && liveTTY[tty] {
			return true
		}
	}
	return false
}
