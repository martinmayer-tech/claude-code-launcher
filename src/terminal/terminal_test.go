package terminal

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func newTestFake(t *testing.T) (*Fake, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "launchers")
	return &Fake{Dir: dir, NewID: func() string { return "uuid-1" }}, dir
}

func TestReq001OpenReturnsWindow(t *testing.T) {
	f, _ := newTestFake(t)
	w, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if w.Title != "ccl:api:uuid-1" {
		t.Fatalf("title %q", w.Title)
	}
	if w.ID == "" || w.TTY == "" {
		t.Fatalf("window id %q and tty %q must be set", w.ID, w.TTY)
	}
	if _, err := os.Stat(w.Launcher); err != nil {
		t.Fatalf("launcher missing: %v", err)
	}
	if got := f.Windows(); len(got) != 1 || got[0].ID != w.ID {
		t.Fatalf("fake lists %v", got)
	}
}

func TestReq001RejectsInvalidRequest(t *testing.T) {
	long := strings.Repeat("a", 256)
	cases := map[string]OpenRequest{
		"empty name":      {Name: "", Dir: "/tmp", Command: "claude"},
		"newline in name": {Name: "a\nb", Dir: "/tmp", Command: "claude"},
		"escape in name":  {Name: "a\x1bb", Dir: "/tmp", Command: "claude"},
		"long name":       {Name: long, Dir: "/tmp", Command: "claude"},
		"empty folder":    {Name: "api", Dir: "", Command: "claude"},
		"empty command":   {Name: "api", Dir: "/tmp", Command: ""},
		"nul in argument": {Name: "api", Dir: "/tmp", Command: "claude", Args: []string{"a\x00b"}},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			f, dir := newTestFake(t)
			_, err := f.Open(t.Context(), req)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("err %v, want ErrInvalid", err)
			}
			entries, _ := os.ReadDir(dir)
			if len(entries) != 0 {
				t.Fatalf("wrote files: %v", entries)
			}
		})
	}
}

func TestReq001CloseTwice(t *testing.T) {
	f, _ := newTestFake(t)
	w, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(t.Context(), w); err != nil {
		t.Fatalf("first close: %v", err)
	}
	if err := f.Close(t.Context(), w); !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("second close: %v, want ErrWindowNotFound", err)
	}
	if got := f.Windows(); len(got) != 0 {
		t.Fatalf("fake still lists %v", got)
	}
}

func TestReq001TitleAndUUID(t *testing.T) {
	if got := Title("api", "u"); got != "ccl:api:u" {
		t.Fatalf("Title %q", got)
	}
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	a, b := NewUUID(), NewUUID()
	if !re.MatchString(a) || a == b {
		t.Fatalf("uuids %q and %q", a, b)
	}
}

func TestReq001FakeDefaultsToRandomUUID(t *testing.T) {
	f := &Fake{Dir: filepath.Join(t.TempDir(), "launchers")}
	w, err := f.Open(t.Context(), OpenRequest{Name: "api", Dir: "/tmp", Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(w.Title, "ccl:api:") || len(w.Title) != len("ccl:api:")+36 {
		t.Fatalf("title %q", w.Title)
	}
}
