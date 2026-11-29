// Package tui draws the ccl terminal screen. It lists projects and sessions
// and calls a Backend to open, resume, and close them. It imports no other
// package of the repo.
package tui

import "time"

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
}

// PastSession is one earlier session of a project that resume can reopen.
type PastSession struct {
	ID         string
	Title      string
	LastActive time.Time
}

// Backend is every call the TUI makes. The cli component implements it. The
// calls that act return a one-line result for the status line.
type Backend interface {
	Projects() ([]Project, error)
	Sessions() ([]Session, error)
	PastSessions(project string) ([]PastSession, error)
	Open(project string) (string, error)
	Resume(project, id string) (string, error)
	Close(name string) (string, error)
	Snapshot() (string, error)
	Restore() (string, error)
}
