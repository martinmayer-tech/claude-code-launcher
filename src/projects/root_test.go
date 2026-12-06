package projects

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rootStore(t *testing.T) *Store {
	t.Helper()
	return &Store{Dir: filepath.Join(t.TempDir(), "data", "projects")}
}

func TestReq001RootDefaultsToHomeD(t *testing.T) {
	got, err := rootStore(t).Root("/Users/x")
	if err != nil || got != "/Users/x/d" {
		t.Fatalf("Root = %q, %v", got, err)
	}
}

func TestReq001SetRootSavesAPrivateFile(t *testing.T) {
	s := rootStore(t)
	if err := s.SetRoot("/tmp/code"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Root("/Users/x")
	if err != nil || got != "/tmp/code" {
		t.Fatalf("Root = %q, %v", got, err)
	}
	info, err := os.Stat(filepath.Join(filepath.Dir(s.Dir), "root"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("root file: %v, %v", info, err)
	}
}

func TestReq001SetRootRefusesARelativePathOrANewline(t *testing.T) {
	s := rootStore(t)
	for _, bad := range []string{"code", "", "/a\nb"} {
		if err := s.SetRoot(bad); err == nil {
			t.Errorf("SetRoot(%q) saved", bad)
		}
	}
}

func TestReq001BadRootFileFailsAndNamesIt(t *testing.T) {
	s := rootStore(t)
	file := filepath.Join(filepath.Dir(s.Dir), "root")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"code\n", ""} {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Root("/Users/x"); err == nil || !strings.Contains(err.Error(), file) {
			t.Errorf("Root with %q: %v", text, err)
		}
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Root("/Users/x"); err == nil {
		t.Error("an unreadable root file must fail")
	}
}

func TestReq002DefaultName(t *testing.T) {
	for folder, want := range map[string]string{
		"/h/d/ravintio/zero":    "ravintio-zero",
		"/h/d/a/b/c":            "a-b-c",
		"/h/d/ravintio":         "ravintio",
		"/h/d":                  "d",
		"/h/other/app":          "app",
		"/h/dx/app":             "app",
		"/h/d/..hidden/app":     "..hidden-app",
		"/h/d/ravintio/zero/..": "ravintio",
	} {
		if got := DefaultName("/h/d", folder); got != want {
			t.Errorf("DefaultName(%q) = %q, want %q", folder, got, want)
		}
	}
}

func TestReq002DefaultNameFollowsSymlinks(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	if err := os.MkdirAll(filepath.Join(target, "a", "b"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{
		{link, filepath.Join(target, "a", "b")},
		{target, filepath.Join(link, "a", "b")},
		{link, filepath.Join(link, "a", "b")},
	} {
		if got := DefaultName(c[0], c[1]); got != "a-b" {
			t.Errorf("DefaultName(%q, %q) = %q", c[0], c[1], got)
		}
	}
}
