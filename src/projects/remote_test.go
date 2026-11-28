package projects

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newStoreWith(t *testing.T, name, path string) *Store {
	t.Helper()
	s := &Store{Dir: filepath.Join(t.TempDir(), "projects")}
	if err := s.Add(name, path); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestReq001MissingFileMeansOff(t *testing.T) {
	s := newStoreWith(t, "app", "/work/app")
	p, err := s.Get("app")
	if err != nil || p.RemoteControl {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestReq001OnlyOnTurnsItOn(t *testing.T) {
	cases := map[string]bool{"on\n": true, "on": true, "off\n": false, "ON": false, "yes": false, "": false}
	for text, want := range cases {
		s := newStoreWith(t, "app", "/work/app")
		if err := os.WriteFile(filepath.Join(s.Dir, "app", "remote-control"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		p, err := s.Get("app")
		if err != nil || p.RemoteControl != want {
			t.Errorf("text %q: got %+v, %v, want %v", text, p, err, want)
		}
	}
}

func TestReq001UnreadableFileMeansOff(t *testing.T) {
	s := newStoreWith(t, "app", "/work/app")
	// A folder in place of the file makes the read fail.
	if err := os.Mkdir(filepath.Join(s.Dir, "app", "remote-control"), 0o700); err != nil {
		t.Fatal(err)
	}
	p, err := s.Get("app")
	if err != nil || p.RemoteControl {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestReq001SetSurvivesANewHandle(t *testing.T) {
	s := newStoreWith(t, "app", "/work/app")
	if err := s.SetRemoteControl("app", true); err != nil {
		t.Fatal(err)
	}
	p, err := (&Store{Dir: s.Dir}).Get("app")
	if err != nil || !p.RemoteControl {
		t.Fatalf("got %+v, %v", p, err)
	}
	if err := s.SetRemoteControl("app", false); err != nil {
		t.Fatal(err)
	}
	p, _ = (&Store{Dir: s.Dir}).Get("app")
	if p.RemoteControl {
		t.Fatal("setting stayed on")
	}
	entries, _ := os.ReadDir(filepath.Join(s.Dir, "app"))
	if len(entries) != 2 {
		t.Fatalf("project folder holds %d files, want 2", len(entries))
	}
}

func TestReq001SetOnUnknownProjectFails(t *testing.T) {
	s := newStoreWith(t, "app", "/work/app")
	if err := s.SetRemoteControl("ghost", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "ghost")); err == nil {
		t.Fatal("set created a folder")
	}
	if err := s.SetRemoteControl("../x", true); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("got %v", err)
	}
}

func TestReq001ListCarriesTheSetting(t *testing.T) {
	s := newStoreWith(t, "app", "/work/app")
	_ = s.SetRemoteControl("app", true)
	list, err := s.List()
	if err != nil || len(list) != 1 || !list[0].RemoteControl {
		t.Fatalf("got %+v, %v", list, err)
	}
}

func TestReq001ByPathMatchesGivenAndResolvedPath(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	link := filepath.Join(root, "link")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	resolved, _ := filepath.EvalSymlinks(target)
	s := newStoreWith(t, "app", link)
	for _, q := range []string{link, resolved, link + "/"} {
		p, ok, err := s.ByPath(q)
		if err != nil || !ok || p.Name != "app" {
			t.Errorf("ByPath(%q) = %+v, %v, %v", q, p, ok, err)
		}
	}
	if _, ok, _ := s.ByPath(filepath.Join(root, "other")); ok {
		t.Fatal("matched a folder with no project")
	}
}

func TestReq001ByPathWithNoStoreFolderFindsNothing(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "none")}
	if _, ok, err := s.ByPath("/x"); ok || err != nil {
		t.Fatalf("got %v, %v", ok, err)
	}
}
