package lifecycle

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReq003TakeLockRefusesALiveHolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ccl")
	release, err := TakeLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := TakeLock(dir); !errors.Is(err, ErrLocked) {
		t.Fatalf("second TakeLock error = %v, want ErrLocked", err)
	}
	release()
	again, err := TakeLock(dir)
	if err != nil {
		t.Fatalf("TakeLock after release: %v", err)
	}
	again()
}

func TestReq003TakeLockTakesOverAStaleLock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ccl")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	stale := []byte(`{"pid":999999999,"startedAt":"2026-11-24T01:00:00Z"}`)
	if err := os.WriteFile(filepath.Join(dir, lockFile), stale, 0o600); err != nil {
		t.Fatal(err)
	}
	release, err := TakeLock(dir)
	if err != nil {
		t.Fatalf("a stale lock must give way: %v", err)
	}
	release()
}

func TestReq003JobOpenReadsThePhase(t *testing.T) {
	s := newStore(t)
	open, err := JobOpen(s.dir)
	if err != nil || open {
		t.Fatalf("no file: open %v, err %v, want false", open, err)
	}
	for phase, want := range map[Phase]bool{
		PhaseSnapshotted: true, PhaseClosed: true, PhaseReopening: true, PhaseDone: false,
	} {
		if err := s.save(&File{Phase: phase}); err != nil {
			t.Fatal(err)
		}
		got, err := JobOpen(s.dir)
		if err != nil || got != want {
			t.Fatalf("phase %s: open %v, err %v, want %v", phase, got, err, want)
		}
	}
}

func TestReq003JobOpenReportsAnUnreadableFile(t *testing.T) {
	s := newStore(t)
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, jobFile), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := JobOpen(s.dir); err == nil {
		t.Fatal("JobOpen must return the read error")
	}
}
