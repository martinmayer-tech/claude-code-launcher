package lifecycle

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newStore(t *testing.T) store {
	t.Helper()
	return store{dir: filepath.Join(t.TempDir(), "ccl"), now: func() time.Time { return time.Date(2026, 11, 24, 1, 0, 0, 0, time.UTC) }}
}

func TestReq001MissingFileLoadsAsNone(t *testing.T) {
	_, ok, err := newStore(t).load()
	if err != nil || ok {
		t.Fatalf("load = ok %v, err %v, want no file and no error", ok, err)
	}
}

func TestReq001SaveLoadRoundTripAndModes(t *testing.T) {
	s := newStore(t)
	f := File{Phase: PhaseSnapshotted, Sessions: []Session{{Name: "api", RepoPath: "/r/api", SessionID: "abc", State: StatePending}}}
	if err := s.save(&f); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.load()
	if err != nil || !ok {
		t.Fatalf("load = ok %v, err %v", ok, err)
	}
	if got.SchemaVersion != SchemaVersion || got.Phase != PhaseSnapshotted || len(got.Sessions) != 1 || got.Sessions[0].SessionID != "abc" {
		t.Fatalf("round trip lost data: %+v", got)
	}
	if !got.UpdatedAt.Equal(s.now()) {
		t.Fatalf("updatedAt = %v, want the injected time", got.UpdatedAt)
	}
	assertMode(t, s.dir, 0o700)
	assertMode(t, filepath.Join(s.dir, jobFile), 0o600)
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("%s mode = %o, want %o", path, got, want)
	}
}

func TestReq001FaultBeforeRenameKeepsOldFile(t *testing.T) {
	s := newStore(t)
	f := File{Phase: PhaseSnapshotted}
	if err := s.save(&f); err != nil {
		t.Fatal(err)
	}
	fault := errors.New("power cut")
	s.beforeRename = func() error { return fault }
	f.Phase = PhaseClosed
	if err := s.save(&f); !errors.Is(err, fault) {
		t.Fatalf("save error = %v, want the fault", err)
	}
	s.beforeRename = nil
	got, _, err := s.load()
	if err != nil || got.Phase != PhaseSnapshotted {
		t.Fatalf("after a torn write the file reads %q (err %v), want snapshotted", got.Phase, err)
	}
	entries, _ := os.ReadDir(s.dir)
	for _, e := range entries {
		if e.Name() != jobFile {
			t.Fatalf("temp file %s left behind", e.Name())
		}
	}
}

func TestReq001SchemaVersionRefuses(t *testing.T) {
	s := newStore(t)
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"schemaVersion":2,"phase":"done","sessions":[]}`)
	if err := os.WriteFile(filepath.Join(s.dir, jobFile), body, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.load(); !errors.Is(err, ErrSchemaVersion) {
		t.Fatalf("load error = %v, want ErrSchemaVersion", err)
	}
	after, _ := os.ReadFile(filepath.Join(s.dir, jobFile))
	if string(after) != string(body) {
		t.Fatal("a refused file changed")
	}
}

func TestReq001InvalidJSONFails(t *testing.T) {
	s := newStore(t)
	_ = os.MkdirAll(s.dir, 0o700)
	_ = os.WriteFile(filepath.Join(s.dir, jobFile), []byte("{"), 0o600)
	if _, _, err := s.load(); err == nil {
		t.Fatal("load of invalid JSON returned no error")
	}
}
