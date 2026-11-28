package projects

import (
	"os"
	"path/filepath"
	"testing"
)

func motionStore(t *testing.T) *Store {
	t.Helper()
	return &Store{Dir: filepath.Join(t.TempDir(), "projects")}
}

func TestReq005MissingFileMeansOn(t *testing.T) {
	if !motionStore(t).Motion() {
		t.Fatal("a missing motion file must mean on")
	}
}

func TestReq005OnlyOffTurnsItOff(t *testing.T) {
	cases := map[string]bool{"off\n": false, "off": false, "on\n": true, "": true, "OFF": true, "no": true}
	for text, want := range cases {
		s := motionStore(t)
		if err := os.MkdirAll(filepath.Dir(s.Dir), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(filepath.Dir(s.Dir), "motion"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := s.Motion(); got != want {
			t.Errorf("text %q: got %v, want %v", text, got, want)
		}
	}
}

func TestReq005UnreadableFileMeansOn(t *testing.T) {
	s := motionStore(t)
	// A folder in place of the file makes the read fail.
	if err := os.MkdirAll(filepath.Join(filepath.Dir(s.Dir), "motion"), 0o700); err != nil {
		t.Fatal(err)
	}
	if !s.Motion() {
		t.Fatal("an unreadable motion file must mean on")
	}
}

func TestReq005SetSurvivesANewHandle(t *testing.T) {
	s := motionStore(t)
	if err := s.SetMotion(false); err != nil {
		t.Fatal(err)
	}
	if (&Store{Dir: s.Dir}).Motion() {
		t.Fatal("the new handle must read off")
	}
	if err := s.SetMotion(true); err != nil {
		t.Fatal(err)
	}
	if !(&Store{Dir: s.Dir}).Motion() {
		t.Fatal("the new handle must read on")
	}
}

func TestReq005FileIsPrivateAndLeavesNoTemp(t *testing.T) {
	s := motionStore(t)
	if err := s.SetMotion(false); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(s.Dir)
	info, err := os.Stat(filepath.Join(dir, "motion"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("stat: %v, %v", info, err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("want only the motion file, got %v", entries)
	}
}

func TestReq005SetFailsWhenTheFolderIsAFile(t *testing.T) {
	base := t.TempDir()
	blocker := filepath.Join(base, "data")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &Store{Dir: filepath.Join(blocker, "projects")}
	if err := s.SetMotion(true); err == nil {
		t.Fatal("want an error")
	}
}
