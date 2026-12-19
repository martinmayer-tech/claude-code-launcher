// Package registry owns sessions.json, the durable record of every session
// ccl opened. Other components read and write sessions only through this API.
package registry

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// SchemaVersion is the only sessions.json schema this package reads or writes.
const SchemaVersion = 1

const (
	fileName = "sessions.json"
	lockName = "sessions.lock"
)

// Status is the reconciled state of a session.
type Status string

// The five statuses of a session entry.
const (
	StatusRunning    Status = "running"
	StatusWaiting    Status = "waiting"
	StatusWindowLost Status = "window-lost"
	StatusExited     Status = "exited"
	StatusUnknown    Status = "unknown"
)

// Live reports whether the session has a Claude Code process behind a live
// window. A waiting session is live.
func (s Status) Live() bool { return s == StatusRunning || s == StatusWaiting }

// Errors that callers can test with errors.Is.
var (
	ErrSchemaVersion  = errors.New("registry: unsupported schema version")
	ErrExists         = errors.New("registry: session already exists")
	ErrNotFound       = errors.New("registry: session not found")
	ErrInvalidName    = errors.New("registry: session name is empty")
	ErrNoWindowLister = errors.New("registry: no window lister set")
)

// Entry is the record of one session.
type Entry struct {
	Name      string `json:"name"`
	RepoPath  string `json:"repoPath"`
	SessionID string `json:"sessionId"`
	WindowID  string `json:"windowId"`
	TTY       string `json:"tty"`
	Status    Status `json:"status"`
	// RemoteControl is true when the session started with Remote Control on.
	// A missing field reads as false.
	RemoteControl bool `json:"remoteControl"`
	// EndedAtRestart is true when the last boot ended the session. A missing
	// field reads as false.
	EndedAtRestart bool      `json:"endedAtRestart"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// Registry is a handle on one registry folder. Handles hold no cached state,
// so any number of handles and processes can share a folder.
type Registry struct {
	dir          string
	now          func() time.Time
	windows      WindowLister
	procs        ProcessLister
	states       SessionStateReader
	externals    ExternalSource
	pids         PIDProber
	boot         BootTimeSource
	beforeRename func() error
}

// Option configures a Registry.
type Option func(*Registry)

// WithClock sets the clock that stamps createdAt and updatedAt.
func WithClock(now func() time.Time) Option {
	return func(r *Registry) { r.now = now }
}

// WithWindowLister sets the source of live Terminal windows.
func WithWindowLister(w WindowLister) Option {
	return func(r *Registry) { r.windows = w }
}

// WithProcessLister sets the source of processes on a tty.
func WithProcessLister(p ProcessLister) Option {
	return func(r *Registry) { r.procs = p }
}

// WithSessionStates sets the source of Claude Code session states. Nil turns
// the waiting status off.
func WithSessionStates(s SessionStateReader) Option {
	return func(r *Registry) { r.states = s }
}

// WithExternalSource sets the source of live Claude Code sessions that ccl
// did not open. Nil turns External off.
func WithExternalSource(s ExternalSource) Option {
	return func(r *Registry) { r.externals = s }
}

// WithPIDProber sets the source of the tty and command line of one pid. Nil
// turns the match of session files to entries by process off.
func WithPIDProber(p PIDProber) Option {
	return func(r *Registry) { r.pids = p }
}

// WithBootTime sets the source of the last boot time.
func WithBootTime(b BootTimeSource) Option {
	return func(r *Registry) { r.boot = b }
}

// withBeforeRename injects a fault between the temp write and the rename.
func withBeforeRename(f func() error) Option {
	return func(r *Registry) { r.beforeRename = f }
}

// DefaultDir returns ~/Library/Application Support/ccl.
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "Application Support", "ccl"), nil
}

// Open returns a handle on dir. It touches no file until a call needs one.
func Open(dir string, opts ...Option) *Registry {
	r := &Registry{dir: dir, now: time.Now, procs: defaultProcessLister(), states: ClaudeSessionStates(), externals: DefaultExternals(), pids: defaultPIDProber(), boot: sysctlBoot{}}
	for _, o := range opts {
		o(r)
	}
	return r
}

// List returns every entry, sorted by name. A missing file gives an empty list.
func (r *Registry) List() ([]Entry, error) {
	f, err := r.read()
	if err != nil {
		return nil, err
	}
	return f.Sessions, nil
}

// Add stores a new entry. It sets the timestamps and a default status.
func (r *Registry) Add(e Entry) error {
	if e.Name == "" {
		return ErrInvalidName
	}
	return r.change(func(f *file) (bool, error) {
		if f.find(e.Name) >= 0 {
			return false, fmt.Errorf("%w: %s", ErrExists, e.Name)
		}
		now := r.now().UTC()
		e.CreatedAt, e.UpdatedAt = now, now
		if e.Status == "" {
			e.Status = StatusUnknown
		}
		f.Sessions = append(f.Sessions, e)
		sort.Slice(f.Sessions, func(i, j int) bool { return f.Sessions[i].Name < f.Sessions[j].Name })
		return true, nil
	})
}

// Update applies fn to the entry called name. Name and createdAt stay fixed.
func (r *Registry) Update(name string, fn func(*Entry)) error {
	return r.change(func(f *file) (bool, error) {
		i := f.find(name)
		if i < 0 {
			return false, fmt.Errorf("%w: %s", ErrNotFound, name)
		}
		e := f.Sessions[i]
		fn(&e)
		e.Name, e.CreatedAt = f.Sessions[i].Name, f.Sessions[i].CreatedAt
		e.UpdatedAt = r.now().UTC()
		if e.Status.Live() {
			e.EndedAtRestart = false
		}
		f.Sessions[i] = e
		return true, nil
	})
}

// Remove deletes the entry called name.
func (r *Registry) Remove(name string) error {
	return r.change(func(f *file) (bool, error) {
		i := f.find(name)
		if i < 0 {
			return false, fmt.Errorf("%w: %s", ErrNotFound, name)
		}
		f.Sessions = append(f.Sessions[:i], f.Sessions[i+1:]...)
		return true, nil
	})
}

// RemoveByRepoPath deletes every entry whose repo path equals path and returns
// how many it deleted. A path with no entry deletes nothing and gives no error.
func (r *Registry) RemoveByRepoPath(path string) (int, error) {
	removed := 0
	err := r.change(func(f *file) (bool, error) {
		kept := f.Sessions[:0]
		for _, e := range f.Sessions {
			if e.RepoPath == path {
				removed++
				continue
			}
			kept = append(kept, e)
		}
		f.Sessions = kept
		return removed > 0, nil
	})
	return removed, err
}
