package projects

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReq002AddWritesPathFile(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "projects")}
	if err := s.Add("app", "/work/app"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, "app", "path"))
	if err != nil || string(b) != "/work/app\n" {
		t.Fatalf("path file %q, %v", b, err)
	}
	p, err := s.Get("app")
	if err != nil || p.Path != "/work/app" || p.Name != "app" {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestReq002TakenNameFailsAndKeepsFirst(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	if err := s.Add("app", "/a"); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("app", "/b"); !errors.Is(err, ErrExists) {
		t.Fatalf("got %v", err)
	}
	p, _ := s.Get("app")
	if p.Path != "/a" {
		t.Fatalf("first project path %q", p.Path)
	}
}

func TestReq002InvalidNamesFailBeforeAnyJoin(t *testing.T) {
	root := t.TempDir()
	s := &Store{Dir: filepath.Join(root, "projects")}
	for _, n := range []string{"", ".", "..", "../x", "a/b", "a b", string(make([]byte, 300))} {
		if err := s.Add(n, "/a"); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("Add(%q): %v", n, err)
		}
		if _, err := s.Get(n); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("Get(%q): %v", n, err)
		}
		if err := s.Remove(n); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("Remove(%q): %v", n, err)
		}
	}
	if _, err := os.Stat(s.Dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a failed add created the projects folder")
	}
}

func TestReq002AddFailsWhenFolderCannotBeCreated(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := &Store{Dir: filepath.Join(blocker, "projects")}
	if err := s.Add("app", "/a"); err == nil {
		t.Fatal("want an error")
	}
}

func TestReq003ListSortedAndEmpty(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "projects")}
	list, err := s.List()
	if err != nil || len(list) != 0 || list == nil {
		t.Fatalf("got %v, %v", list, err)
	}
	for _, n := range []string{"b", "a"} {
		if err := s.Add(n, "/"+n); err != nil {
			t.Fatal(err)
		}
	}
	list, err = s.List()
	if err != nil || len(list) != 2 || list[0].Name != "a" || list[1].Path != "/b" {
		t.Fatalf("got %+v, %v", list, err)
	}
}

func TestReq003ListIgnoresStrayFilesAndNamesBadFolder(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	if err := os.WriteFile(filepath.Join(s.Dir, "note.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("ok", "/ok"); err != nil {
		t.Fatal(err)
	}
	if list, err := s.List(); err != nil || len(list) != 1 {
		t.Fatalf("got %v, %v", list, err)
	}
	bad := filepath.Join(s.Dir, "bad")
	if err := os.Mkdir(bad, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Fatal("want an error for a folder with no path file")
	}
	if err := os.WriteFile(filepath.Join(bad, "path"), []byte("relative\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("bad"); err == nil {
		t.Fatal("want an error for a relative path")
	}
}

func TestReq003ListFailsWhenDirIsAFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (&Store{Dir: f}).List(); err == nil {
		t.Fatal("want an error")
	}
}

func TestReq003GetUnknown(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	if _, err := s.Get("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestReq004RemoveDeletesOnlyTheProject(t *testing.T) {
	repo := t.TempDir()
	s := &Store{Dir: t.TempDir()}
	if err := s.Add("app", repo); err != nil {
		t.Fatal(err)
	}
	if err := s.Add("other", "/o"); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("app"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(repo); err != nil {
		t.Fatal("the repo folder is gone")
	}
	if _, err := s.Get("other"); err != nil {
		t.Fatal("another project is gone")
	}
	if err := s.Remove("app"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestReq005RenameMovesTheFolder(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "projects")}
	if err := s.Add("alpha", "/work/alpha"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRemoteControl("alpha", true); err != nil {
		t.Fatal(err)
	}
	if err := s.Rename("alpha", "beta"); err != nil {
		t.Fatal(err)
	}
	p, err := s.Get("beta")
	if err != nil || p.Path != "/work/alpha" || !p.RemoteControl || p.Name != "beta" {
		t.Fatalf("got %+v, %v", p, err)
	}
	if _, err := s.Get("alpha"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the old name still resolves: %v", err)
	}
}

func TestReq005RenameErrorsChangeNothing(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "projects")}
	for _, n := range []string{"alpha", "beta"} {
		if err := s.Add(n, "/work/"+n); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		old, new string
		want     error
	}{
		{"alpha", "beta", ErrExists},
		{"zz", "gamma", ErrNotFound},
		{"alpha", "bad name", ErrInvalidName},
		{"../x", "gamma", ErrInvalidName},
	}
	for _, c := range cases {
		if err := s.Rename(c.old, c.new); !errors.Is(err, c.want) {
			t.Errorf("Rename(%q, %q) = %v, want %v", c.old, c.new, err, c.want)
		}
	}
	list, err := s.List()
	if err != nil || len(list) != 2 || list[0].Name != "alpha" || list[1].Name != "beta" {
		t.Fatalf("the list changed: %+v, %v", list, err)
	}
}

func TestReq005RenameToItselfFails(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "projects")}
	if err := s.Add("alpha", "/work/alpha"); err != nil {
		t.Fatal(err)
	}
	if err := s.Rename("alpha", "alpha"); !errors.Is(err, ErrExists) {
		t.Fatalf("got %v", err)
	}
}
