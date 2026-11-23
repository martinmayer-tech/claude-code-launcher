package repos

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func mkRepo(t *testing.T, root, name string) string {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(p, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReq002ScanGitFoldersOnly(t *testing.T) {
	root := t.TempDir()
	a := mkRepo(t, root, "alpha")
	if err := os.MkdirAll(filepath.Join(root, "plain"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Scan([]string{root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Repo{{"alpha", a}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestReq002ScanWorktreeFile(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "wt")
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, ".git"), []byte("gitdir: x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, _ := Scan([]string{root}, nil)
	if len(got) != 1 || got[0].Name != "wt" {
		t.Fatalf("got %v", got)
	}
}

func TestReq002ScanSkipsBadNamesAndMissingRoots(t *testing.T) {
	root := t.TempDir()
	mkRepo(t, root, "has space")
	good := mkRepo(t, root, "good")
	got, err := Scan([]string{filepath.Join(root, "missing"), root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Path != good {
		t.Fatalf("got %v", got)
	}
}

func TestReq002ScanSortsAndDeduplicates(t *testing.T) {
	root := t.TempDir()
	mkRepo(t, root, "b")
	mkRepo(t, root, "a")
	got, _ := Scan([]string{root, root}, nil)
	if len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" {
		t.Fatalf("got %v", got)
	}
}

func TestReq002ScanKeepsSameNameAtTwoPaths(t *testing.T) {
	r1, r2 := t.TempDir(), t.TempDir()
	mkRepo(t, r1, "app")
	mkRepo(t, r2, "app")
	got, _ := Scan([]string{r1, r2}, nil)
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}

func TestReq002ScanAliases(t *testing.T) {
	root := t.TempDir()
	target := mkRepo(t, root, "long-project-name")
	plain := filepath.Join(root, "notgit")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	aliases := map[string]string{"lp": target, "bad": plain, "gone": filepath.Join(root, "gone")}
	got, err := Scan(nil, aliases)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Repo{{"lp", target}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestReq002ScanAliasKeepsItsNameForARootRepo(t *testing.T) {
	root := t.TempDir()
	p := mkRepo(t, root, "long-project-name")
	got, _ := Scan([]string{root}, map[string]string{"lp": p})
	if len(got) != 2 || got[0].Name != "long-project-name" || got[1].Name != "lp" {
		t.Fatalf("got %v", got)
	}
	r, err := Resolve(got, "lp")
	if err != nil || r.Path != p {
		t.Fatalf("alias does not resolve: %v, %v", r, err)
	}
}

func TestReq002ScanDropsRepeatedNameAndPath(t *testing.T) {
	root := t.TempDir()
	p := mkRepo(t, root, "proj")
	got, _ := Scan([]string{root}, map[string]string{"proj": p})
	if len(got) != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestReq002ScanUnreadableRootFails(t *testing.T) {
	root := t.TempDir()
	f := filepath.Join(root, "afile")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Scan([]string{f}, nil); err == nil {
		t.Fatal("a root that is a file must fail")
	}
}

func TestReq002ListAppliesRootsAndAliases(t *testing.T) {
	home := t.TempDir()
	mkRepo(t, filepath.Join(home, "d"), "one")
	mkRepo(t, home, "elsewhere")
	cfg := Config{Aliases: map[string]string{"el": "~/elsewhere"}}
	roots, got, err := List(cfg, envOf(nil), home)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(roots, []string{filepath.Join(home, "d")}) {
		t.Fatalf("roots %v", roots)
	}
	if len(got) != 2 || got[0].Name != "el" || got[1].Name != "one" {
		t.Fatalf("got %v", got)
	}
}
