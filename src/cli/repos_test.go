package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withRepoEnv points the repos command at a temporary home and environment.
func withRepoEnv(t *testing.T, env map[string]string) string {
	t.Helper()
	home := t.TempDir()
	savedHome, savedEnv := reposHome, reposEnv
	reposHome = func() (string, error) { return home, nil }
	reposEnv = func(k string) string { return env[k] }
	t.Cleanup(func() { reposHome, reposEnv = savedHome, savedEnv })
	return home
}

func gitRepo(t *testing.T, root, name string) string {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(p, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReq002ReposJSON(t *testing.T) {
	root := t.TempDir()
	a := gitRepo(t, root, "alpha")
	gitRepo(t, root, "beta")
	withRepoEnv(t, map[string]string{"CCL_ROOTS": root})
	out, errOut, code := run("repos", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Roots []string
		Repos []struct{ Name, Path string }
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	if len(got.Roots) != 1 || got.Roots[0] != root || len(got.Repos) != 2 || got.Repos[0].Name != "alpha" || got.Repos[0].Path != a {
		t.Fatalf("got %+v", got)
	}
}

func TestReq002ReposTextAndEmpty(t *testing.T) {
	root := t.TempDir()
	withRepoEnv(t, map[string]string{"CCL_ROOTS": root})
	out, _, code := run("repos")
	if code != 0 || !strings.Contains(out, "no repos") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	jout, _, _ := run("repos", "--json")
	if !strings.Contains(jout, `"repos":[]`) {
		t.Fatalf("empty list must print [], got %q", jout)
	}
	gitRepo(t, root, "alpha")
	out, _, code = run("repos")
	if code != 0 || !strings.Contains(out, "alpha  "+filepath.Join(root, "alpha")) {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq001ReposReadsConfig(t *testing.T) {
	home := withRepoEnv(t, nil)
	root := t.TempDir()
	gitRepo(t, root, "fromcfg")
	if err := os.MkdirAll(filepath.Join(home, ".ccl"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := `{"schemaVersion":1,"roots":["` + root + `"]}`
	if err := os.WriteFile(filepath.Join(home, ".ccl", "repos.json"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, code := run("repos")
	if code != 0 || !strings.Contains(out, "fromcfg") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq001ReposBadConfigFails(t *testing.T) {
	home := withRepoEnv(t, nil)
	if err := os.MkdirAll(filepath.Join(home, ".ccl"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(home, ".ccl", "repos.json")
	if err := os.WriteFile(p, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := run("repos")
	if code != 1 || !strings.Contains(errOut, p) {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq001ReposNoHome(t *testing.T) {
	withRepoEnv(t, nil)
	reposHome = func() (string, error) { return "", os.ErrNotExist }
	_, _, code := run("repos")
	if code != 1 {
		t.Fatalf("code %d", code)
	}
}

func TestReq003ReposResolve(t *testing.T) {
	root := t.TempDir()
	gitRepo(t, root, "catalogue")
	gitRepo(t, root, "launcher")
	withRepoEnv(t, map[string]string{"CCL_ROOTS": root})
	out, _, code := run("repos", "cat")
	if code != 0 || !strings.Contains(out, "catalogue") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	jout, _, code := run("repos", "--json", "launcher")
	var got struct{ Repo struct{ Name, Path string } }
	if err := json.Unmarshal([]byte(jout), &got); err != nil || code != 0 || got.Repo.Name != "launcher" {
		t.Fatalf("code %d, stdout %q, err %v", code, jout, err)
	}
}

func TestReq003ReposAmbiguousNamesCandidates(t *testing.T) {
	root := t.TempDir()
	gitRepo(t, root, "app-api")
	gitRepo(t, root, "app-web")
	withRepoEnv(t, map[string]string{"CCL_ROOTS": root})
	out, errOut, code := run("repos", "app")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	if !strings.Contains(errOut, "app-api") || !strings.Contains(errOut, "app-web") {
		t.Fatalf("stderr %q does not name both candidates", errOut)
	}
}

func TestReq003ReposUnknownAndInvalid(t *testing.T) {
	root := t.TempDir()
	gitRepo(t, root, "app")
	withRepoEnv(t, map[string]string{"CCL_ROOTS": root})
	if _, _, code := run("repos", "zzz"); code != 1 {
		t.Fatalf("unknown: code %d", code)
	}
	for _, bad := range []string{"../x", "a/b", ".."} {
		if _, _, code := run("repos", bad); code != 2 {
			t.Fatalf("%q: code %d", bad, code)
		}
	}
	if _, _, code := run("repos", "a", "b"); code != 2 {
		t.Fatalf("two names: code %d", code)
	}
}

func TestReq003ReposListedInHelp(t *testing.T) {
	out, _, _ := run("--help")
	if !strings.Contains(out, "repos") {
		t.Fatalf("help %q lacks repos", out)
	}
}
