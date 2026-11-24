package lifecycle

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// lockInfo is the JSON shape of job.lock.
type lockInfo struct {
	PID       int       `json:"pid"`
	StartedAt time.Time `json:"startedAt"`
}

// lock takes job.lock for pid. A live holder gives ErrLocked. A lock whose
// pid does not run, or that holds no valid record, is stale and gives way.
// The returned function releases the lock.
func (s store) lock(pid int, alive func(int) bool) (func(), error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(s.dir, lockFile)
	body, err := json.Marshal(lockInfo{PID: pid, StartedAt: s.now().UTC()})
	if err != nil {
		return nil, err
	}
	for range 3 {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_, werr := f.Write(body)
			if cerr := f.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				_ = os.Remove(path)
				return nil, werr
			}
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		held, ok := readLock(path)
		if ok && alive(held.PID) {
			return nil, fmt.Errorf("%w: pid %d since %s. Delete %s if that process is gone", ErrLocked, held.PID, held.StartedAt.Format(time.RFC3339), path)
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("%w: %s changed while the job took it", ErrLocked, path)
}

// readLock reads the lock record. It reports false for a missing or invalid file.
func readLock(path string) (lockInfo, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return lockInfo{}, false
	}
	var l lockInfo
	if err := json.Unmarshal(b, &l); err != nil || l.PID <= 0 {
		return lockInfo{}, false
	}
	return l, true
}

// TakeLock takes job.lock in dir for the current process. A live holder gives
// ErrLocked. A stale lock gives way. The returned function releases the lock.
func TakeLock(dir string) (func(), error) {
	return store{dir: dir, now: time.Now}.lock(os.Getpid(), defaultAlive)
}

// JobOpen reports whether job.json in dir holds a phase other than done. A
// missing file reports false.
func JobOpen(dir string) (bool, error) {
	f, ok, err := store{dir: dir, now: time.Now}.load()
	if err != nil || !ok {
		return false, err
	}
	return f.Phase != PhaseDone, nil
}
