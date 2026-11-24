// Package lifecycle owns the job file and its lock. A job records the running
// sessions, closes them, and reopens each one exactly once, even when the
// process that runs it stops part way.
package lifecycle

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SchemaVersion is the only job.json schema this package reads or writes.
const SchemaVersion = 1

const (
	jobFile  = "job.json"
	lockFile = "job.lock"
	// maxJobBytes caps the job file that load reads.
	maxJobBytes = 1 << 20
)

// Errors that callers test with errors.Is.
var (
	// ErrSchemaVersion marks a job file with another schema version.
	ErrSchemaVersion = errors.New("lifecycle: unsupported job schema version")
	// ErrJobOpen marks a job that has not reached the phase done.
	ErrJobOpen = errors.New("lifecycle: a job is still open. Run ccl restore")
	// ErrLocked marks a job lock that a running process holds.
	ErrLocked = errors.New("lifecycle: another job holds the lock")
)

// Phase is the stage of a job.
type Phase string

// The four phases, in the order a job runs them.
const (
	PhaseSnapshotted Phase = "snapshotted"
	PhaseClosed      Phase = "closed"
	PhaseReopening   Phase = "reopening"
	PhaseDone        Phase = "done"
)

// State is the progress of one session in a job.
type State string

// The six session states.
const (
	StatePending      State = "pending"
	StateClosed       State = "closed"
	StateCloseFailed  State = "close-failed"
	StateReopened     State = "reopened"
	StateReopenFailed State = "reopen-failed"
	StateSkipped      State = "skipped"
)

// Session is one snapshot session. It copies a registry entry.
type Session struct {
	Name      string `json:"name"`
	RepoPath  string `json:"repoPath"`
	SessionID string `json:"sessionId"`
	State     State  `json:"state"`
	Detail    string `json:"detail"`
	// Hub marks the hub session. The reopen runs it after every other session.
	Hub bool `json:"hub,omitempty"`
}

// File is the JSON shape of job.json.
type File struct {
	SchemaVersion int       `json:"schemaVersion"`
	Phase         Phase     `json:"phase"`
	StartedAt     time.Time `json:"startedAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	Sessions      []Session `json:"sessions"`
}

// store reads and writes job.json and job.lock in one folder.
type store struct {
	dir string
	now func() time.Time
	// beforeRename injects a fault between the temp write and the rename.
	beforeRename func() error
}

// load reads the job file. It reports false when no file exists.
func (s store) load() (File, bool, error) {
	path := filepath.Join(s.dir, jobFile)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return File{}, false, nil
	}
	if err != nil {
		return File{}, false, err
	}
	if info.Size() > maxJobBytes {
		return File{}, false, fmt.Errorf("lifecycle: %s is larger than %d bytes", jobFile, maxJobBytes)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return File{}, false, err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return File{}, false, fmt.Errorf("lifecycle: %s is not valid JSON: %w", jobFile, err)
	}
	if f.SchemaVersion != SchemaVersion {
		return File{}, false, fmt.Errorf("%w: %d", ErrSchemaVersion, f.SchemaVersion)
	}
	return f, true, nil
}

// save stamps and writes the whole file through a temp file, an fsync, and a
// rename, so a stop leaves either the old file or the new one.
func (s store) save(f *File) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	f.SchemaVersion = SchemaVersion
	f.UpdatedAt = s.now().UTC()
	if f.StartedAt.IsZero() {
		f.StartedAt = f.UpdatedAt
	}
	if f.Sessions == nil {
		f.Sessions = []Session{}
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(s.dir, jobFile, b, s.beforeRename)
}

// writeAtomic writes b to dir/name through a temp file, an fsync, and a
// rename, with mode 0600 in a folder of mode 0700. before runs between the
// temp write and the rename.
func writeAtomic(dir, name string, b []byte, before func() error) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, name+".tmp-*")
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	if before != nil {
		if err := before(); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, name)); err != nil {
		return err
	}
	keep = true
	return nil
}
