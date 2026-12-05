package projects

import (
	"os"
	"path/filepath"
	"testing"
)

func writeRoot(t *testing.T, s *Store, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(filepath.Dir(s.Dir), "root"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReq001UnusableRootFileMeansTheDefault(t *testing.T) {
	want := filepath.Join("/home/u", "d")
	if got := motionStore(t).Root("/home/u"); got != want {
		t.Errorf("missing file: got %q, want %q", got, want)
	}
	for _, text := range []string{"", "\n", "relative/path\n"} {
		s := motionStore(t)
		writeRoot(t, s, text)
		if got := s.Root("/home/u"); got != want {
			t.Errorf("text %q: got %q, want %q", text, got, want)
		}
	}
}

func TestReq001SetRootSurvivesANewHandle(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "data", "projects")}
	if err := s.SetRoot("/srv/code"); err != nil {
		t.Fatal(err)
	}
	if got := (&Store{Dir: s.Dir}).Root("/home/u"); got != "/srv/code" {
		t.Errorf("got %q", got)
	}
}

func TestReq001SetRootRefusesARelativePath(t *testing.T) {
	s := motionStore(t)
	if err := s.SetRoot("code"); err == nil {
		t.Fatal("a relative path must fail")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(s.Dir), "root")); err == nil {
		t.Fatal("a failed set wrote the root file")
	}
}

func TestReq002DefaultNameJoinsThePathUnderTheRoot(t *testing.T) {
	cases := []struct{ root, folder, want string }{
		{"/h/d", "/h/d/ravintio/zero", "ravintio-zero"},
		{"/h/d", "/h/d/a/b/c", "a-b-c"},
		{"/h/d/", "/h/d/solo", "solo"},
		{"/h/d", "/h/d", "d"},
		{"/h/d", "/h/other/app", "app"},
		{"/h/d", "/h/dx/app", "app"},
		{"/h/d", "/h", "h"},
		{"/h/d", "/h/d/..x/app", "..x-app"},
	}
	for _, c := range cases {
		if got := DefaultName(c.root, c.folder); got != c.want {
			t.Errorf("DefaultName(%q, %q) = %q, want %q", c.root, c.folder, got, c.want)
		}
	}
}

func TestReq002DefaultNameFollowsASymlinkedRoot(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(base, "real", "repo", "app")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(filepath.Join(base, "real"), link); err != nil {
		t.Fatal(err)
	}
	if got := DefaultName(link, folder); got != "repo-app" {
		t.Errorf("symlinked root: got %q", got)
	}
}
