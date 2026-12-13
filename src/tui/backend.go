// Package tui draws the ccl terminal screen. It lists projects and sessions
// and calls a Backend to open, resume, and close them. It imports no other
// package of the repo.
package tui

import (
	"errors"
	"time"
)

// ErrNotTrusted marks an add that failed because Claude Code does not trust the
// folder. The backend wraps it, and the model offers the trust window.
var ErrNotTrusted = errors.New("folder is not trusted by Claude Code")

// Project is one project row.
type Project struct {
	Name          string
	Path          string
	RemoteControl bool
}

// Session is one session row.
type Session struct {
	Name          string
	Repo          string
	Status        string
	RemoteControl bool
	// External is true for a live Claude Code session that ccl did not open.
	// It has no registry entry, and PID names its process.
	External bool
	PID      int
	// WaitingSince is when a waiting session started to wait. It is zero when
	// the start is not known.
	WaitingSince time.Time
	// EndedAtRestart is true for a session that the last boot ended.
	EndedAtRestart bool
}

// GitState is the git state of one project folder.
type GitState struct {
	// Branch is the branch name, or the short hash of a detached head. It is
	// empty for a folder with no branch.
	Branch string `json:"branch"`
	// Dirty is true when a tracked file has a change.
	Dirty bool `json:"dirty"`
}

// PastSession is one earlier session of a project that resume can reopen.
type PastSession struct {
	ID         string
	Title      string
	LastActive time.Time
}

// UpdateState is the progress of the update job that the TUI started.
type UpdateState struct {
	// Done is true once the job has finished.
	Done bool
	// Failed is true when the finished job reports a failure.
	Failed bool
	// Text is the one-line result for the status line.
	Text string
}

// Backend is every call the TUI makes. The cli component implements it. The
// calls that act return a one-line result for the status line.
type Backend interface {
	Projects() ([]Project, error)
	Sessions() ([]Session, error)
	// GitStates reads the git state of each folder. The map has one entry for
	// each folder with a branch.
	GitStates(paths []string) map[string]GitState
	PastSessions(project string) ([]PastSession, error)
	Open(project string) (string, error)
	Resume(project, id string) (string, error)
	Close(name string) (string, error)
	// Focus brings the Terminal window of the named live session to the front.
	Focus(name string) (string, error)
	// FocusExternal brings the Terminal window of an external session to the
	// front. It finds the window by the tty of the pid.
	FocusExternal(pid int) (string, error)
	// DropOld removes each exited session that is more than 7 days old. The
	// model calls it once, before the first load.
	DropOld() error
	// Forget removes the entry of one exited session. It refuses any other status.
	Forget(name string) (string, error)
	// NotifyEnabled reports whether the notify setting is on.
	NotifyEnabled() bool
	// Notify shows one macOS notification with the title and text.
	Notify(title, text string) error
	Snapshot() (string, error)
	Restore() (string, error)
	// AddProject checks that Claude Code trusts the folder at path and saves it
	// as a project of that name. It opens no window.
	AddProject(path, name string) (string, error)
	// AddProjectAfterTrust opens Claude Code in the folder, waits up to 2
	// minutes for the trust flag, and saves the project. It returns when the
	// wait ends.
	AddProjectAfterTrust(path, name string) (string, error)
	// DefaultName returns the name that ccl project add gives the folder at path.
	DefaultName(path string) (string, error)
	// RemoveProject deletes the project entry. It leaves the folder and every
	// session alone.
	RemoveProject(name string) (string, error)
	// RenameProject renames a project in place.
	RenameProject(oldName, newName string) (string, error)
	// SetRemoteControl turns the Remote Control setting of a project on or off.
	SetRemoteControl(name string, on bool) (string, error)
	// Update starts the update job and returns at once.
	Update() (string, error)
	// UpdateStatus reports the job that started at or after since.
	UpdateStatus(since time.Time) (UpdateState, error)
	// Copy writes text to the system clipboard.
	Copy(text string) error
	// Paste returns the text on the system clipboard.
	Paste() (string, error)
}
