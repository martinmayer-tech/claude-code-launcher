package projects

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReq001MissingNotifyFileMeansOn(t *testing.T) {
	if !motionStore(t).Notify() {
		t.Fatal("a missing notify file must mean on")
	}
}

func TestReq001OnlyOffTurnsNotifyOff(t *testing.T) {
	cases := map[string]bool{"off\n": false, "off": false, "on\n": true, "": true, "OFF": true, "no": true}
	for text, want := range cases {
		s := motionStore(t)
		if err := os.MkdirAll(filepath.Dir(s.Dir), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(filepath.Dir(s.Dir), "notify"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := s.Notify(); got != want {
			t.Errorf("text %q: got %v, want %v", text, got, want)
		}
	}
}

func TestReq001SetNotifyPersistsAndStaysPrivate(t *testing.T) {
	s := motionStore(t)
	if err := s.SetNotify(false); err != nil {
		t.Fatal(err)
	}
	if (&Store{Dir: s.Dir}).Notify() {
		t.Fatal("a new handle must read off")
	}
	info, err := os.Stat(filepath.Join(filepath.Dir(s.Dir), "notify"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("stat: %v, %v", info, err)
	}
	if err := s.SetNotify(true); err != nil {
		t.Fatal(err)
	}
	if !(&Store{Dir: s.Dir}).Notify() {
		t.Fatal("a new handle must read on")
	}
}

func TestReq001NotifyAndMotionAreSeparate(t *testing.T) {
	s := motionStore(t)
	if err := s.SetNotify(false); err != nil {
		t.Fatal(err)
	}
	if !s.Motion() {
		t.Fatal("the notify file must not change motion")
	}
}
