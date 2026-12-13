package lifecycle

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReq002ExclusiveHoldsAndReleasesTheLock(t *testing.T) {
	j := &Job{Dir: t.TempDir()}
	path := filepath.Join(j.Dir, lockFile)
	ran := false
	err := j.Exclusive(func() error {
		ran = true
		if _, err := os.Stat(path); err != nil {
			t.Errorf("no lock while fn runs: %v", err)
		}
		return nil
	})
	if err != nil || !ran {
		t.Fatalf("ran %t, err %v", ran, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lock stays: %v", err)
	}
}

func TestReq002ExclusiveReturnsTheErrorAndReleases(t *testing.T) {
	j := &Job{Dir: t.TempDir()}
	want := errors.New("boom")
	if err := j.Exclusive(func() error { return want }); !errors.Is(err, want) {
		t.Fatalf("err %v", err)
	}
	if _, err := os.Stat(filepath.Join(j.Dir, lockFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lock stays: %v", err)
	}
}

func TestReq002ExclusiveRefusesALiveHolder(t *testing.T) {
	j := &Job{Dir: t.TempDir()}
	release, err := TakeLock(j.Dir)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ran := false
	err = j.Exclusive(func() error { ran = true; return nil })
	if !errors.Is(err, ErrLocked) || ran {
		t.Fatalf("ran %t, err %v", ran, err)
	}
}
