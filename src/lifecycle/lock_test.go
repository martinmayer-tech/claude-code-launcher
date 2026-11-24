package lifecycle

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func alive(pids ...int) func(int) bool {
	return func(pid int) bool {
		for _, p := range pids {
			if p == pid {
				return true
			}
		}
		return false
	}
}

func TestReq001LiveLockRefuses(t *testing.T) {
	s := newStore(t)
	release, err := s.lock(100, alive(100))
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	_, err = s.lock(200, alive(100, 200))
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("second lock error = %v, want ErrLocked", err)
	}
	if !strings.Contains(err.Error(), "pid 100") || !strings.Contains(err.Error(), "2026-11-24T01:00:00Z") {
		t.Fatalf("error %q must name the pid and the start time", err)
	}
}

func TestReq001StaleLockGivesWay(t *testing.T) {
	s := newStore(t)
	if _, err := s.lock(100, alive(100)); err != nil {
		t.Fatal(err)
	}
	release, err := s.lock(200, alive(200)) // pid 100 no longer runs
	if err != nil {
		t.Fatalf("a stale lock must give way: %v", err)
	}
	release()
	if _, err := os.Stat(filepath.Join(s.dir, lockFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("release left the lock: %v", err)
	}
}

func TestReq001CorruptLockCountsAsStale(t *testing.T) {
	s := newStore(t)
	_ = os.MkdirAll(s.dir, 0o700)
	_ = os.WriteFile(filepath.Join(s.dir, lockFile), []byte("not json"), 0o600)
	release, err := s.lock(200, alive(200))
	if err != nil {
		t.Fatalf("a corrupt lock must give way: %v", err)
	}
	release()
}

func TestReq001LockModeAndContent(t *testing.T) {
	s := newStore(t)
	release, err := s.lock(100, alive(100))
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	assertMode(t, filepath.Join(s.dir, lockFile), 0o600)
	b, _ := os.ReadFile(filepath.Join(s.dir, lockFile))
	if !strings.Contains(string(b), `"pid":100`) {
		t.Fatalf("lock file %q lacks the pid", b)
	}
}
