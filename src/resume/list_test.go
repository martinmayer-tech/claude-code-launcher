package resume

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// project writes a transcript into a project folder under root.
func project(t *testing.T, root, folder, id, content string, mod time.Time) {
	t.Helper()
	dir := filepath.Join(root, folder)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, id+".jsonl")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func conv(cwd, entry, title string) string {
	s := `{"type":"user","cwd":"` + cwd + `","entrypoint":"` + entry + `"}` + "\n"
	if title != "" {
		s += `{"type":"custom-title","customTitle":"` + title + `"}` + "\n"
	}
	return s
}

func TestReq002MatchesByRecordFolder(t *testing.T) {
	root, repo := t.TempDir(), t.TempDir()
	now := time.Now()
	// The folder names mislead: the matching transcript sits in a folder
	// that names another path.
	project(t, root, "-some-other-path", "aaa-1", conv(repo, "cli", "Mine"), now)
	project(t, root, filepath.Base(repo), "bbb-2", conv("/elsewhere", "cli", "Not mine"), now)
	got, err := ListSessions(root, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "aaa-1" || got[0].Title != "Mine" {
		t.Fatalf("got %+v", got)
	}
}

func TestReq002SkipRules(t *testing.T) {
	root, repo := t.TempDir(), t.TempDir()
	now := time.Now()
	project(t, root, "p", "print-1", conv(repo, "sdk-cli", "Print"), now)
	project(t, root, "p", "empty-1", "", now)
	project(t, root, "p", "nocwd-1", `{"type":"user"}`+"\n", now)
	project(t, root, "p", "keep-1", conv(repo, "cli", "Keep"), now)
	if err := os.WriteFile(filepath.Join(root, "p", "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "p", "sub.jsonl"), 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := ListSessions(root, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "keep-1" {
		t.Fatalf("got %+v", got)
	}
}

func TestReq002NewestFirstAndEmptyCases(t *testing.T) {
	root, repo, other := t.TempDir(), t.TempDir(), t.TempDir()
	now := time.Now()
	project(t, root, "p", "old-1", conv(repo, "cli", "Old"), now.Add(-2*time.Hour))
	project(t, root, "p", "new-1", conv(repo, "cli", "New"), now)
	got, err := ListSessions(root, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "new-1" || got[1].ID != "old-1" {
		t.Fatalf("order %+v", got)
	}
	none, err := ListSessions(root, other)
	if err != nil || len(none) != 0 {
		t.Fatalf("other repo: %v %v", none, err)
	}
	missing, err := ListSessions(filepath.Join(root, "absent"), repo)
	if err != nil || len(missing) != 0 {
		t.Fatalf("missing root: %v %v", missing, err)
	}
}

func TestReq002FollowsSymlinks(t *testing.T) {
	root, repo := t.TempDir(), t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	project(t, root, "p", "s-1", conv(repo, "cli", "Linked"), time.Now())
	got, err := ListSessions(root, link)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestReq002DefaultRoot(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", "/cfg")
	if got := DefaultRoot(); got != "/cfg/projects" {
		t.Fatalf("got %q", got)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("HOME", "/home/x")
	if got := DefaultRoot(); got != "/home/x/.claude/projects" {
		t.Fatalf("got %q", got)
	}
}

func TestReq002UnreadableRootIsAnError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ListSessions(file, "/repo"); err == nil {
		t.Fatal("want an error")
	}
}
