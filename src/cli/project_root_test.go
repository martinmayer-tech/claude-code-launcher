package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mkFolder(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

// trust writes a claude.json that trusts each folder.
func (e *projectEnv) trust(t *testing.T, folders ...string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(e.home, ".claude.json"), []byte(trustJSON(folders...)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReq001ProjectRootPrintsTheDefault(t *testing.T) {
	e := newProjectEnv(t, "")
	out, errOut, code := run("project", "root")
	if code != 0 || errOut != "" || strings.TrimSpace(out) != filepath.Join(e.home, "d") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestReq001ProjectRootSavesAnAbsoluteFolder(t *testing.T) {
	e := newProjectEnv(t, "")
	want := mkFolder(t, e.home, "code")
	out, errOut, code := run("project", "root", "~/code")
	if code != 0 || errOut != "" || strings.TrimSpace(out) != want {
		t.Fatalf("set: code %d, stdout %q, stderr %q", code, out, errOut)
	}
	out, _, code = run("project", "root", "--json")
	if code != 0 || !strings.Contains(out, `"root"`) || !strings.Contains(out, want) {
		t.Fatalf("read: code %d, stdout %q", code, out)
	}
}

func TestReq001ProjectRootRefusesBadInput(t *testing.T) {
	e := newProjectEnv(t, "")
	if _, errOut, code := run("project", "root", filepath.Join(e.home, "gone")); code != 1 || !strings.Contains(errOut, "gone") {
		t.Errorf("missing folder: code %d, stderr %q", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(e.data, "root")); err == nil {
		t.Error("a failed set wrote the root file")
	}
	for _, args := range [][]string{{"a", "b"}, {"--nope"}, {""}} {
		if _, _, code := run(append([]string{"project", "root"}, args...)...); code != 2 {
			t.Errorf("%q: code %d, want 2", args, code)
		}
	}
	if err := os.WriteFile(filepath.Join(e.data, "root"), []byte("code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run("project", "root"); code != 1 || !strings.Contains(errOut, filepath.Join(e.data, "root")) {
		t.Errorf("bad file: code %d, stderr %q", code, errOut)
	}
}

func TestReq002AddNamesAProjectAfterItsPath(t *testing.T) {
	e := newProjectEnv(t, "")
	nested := mkFolder(t, e.home, "d", "ravintio", "zero")
	direct := mkFolder(t, e.home, "d", "solo")
	outside := mkFolder(t, e.home, "other", "app")
	e.trust(t, nested, direct, outside)
	for folder, want := range map[string]string{nested: "ravintio-zero", direct: "solo", outside: "app"} {
		out, errOut, code := run("project", "add", folder)
		if code != 0 || !strings.Contains(out, "Added project "+want+" (") {
			t.Errorf("%s: code %d, stdout %q, stderr %q", folder, code, out, errOut)
		}
	}
}

func TestReq002AddUsesTheSetRootAndNameOverrides(t *testing.T) {
	e := newProjectEnv(t, "")
	nested := mkFolder(t, e.home, "code", "a", "b")
	other := mkFolder(t, e.home, "code", "c", "d")
	e.trust(t, nested, other)
	if _, errOut, code := run("project", "root", filepath.Join(e.home, "code")); code != 0 {
		t.Fatal(errOut)
	}
	if out, errOut, code := run("project", "add", nested); code != 0 || !strings.Contains(out, "Added project a-b (") {
		t.Errorf("set root: code %d, stdout %q, stderr %q", code, out, errOut)
	}
	if out, errOut, code := run("project", "add", other, "--name", "demo"); code != 0 || !strings.Contains(out, "Added project demo (") {
		t.Errorf("--name: code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestReq002AddWithABadRootFile(t *testing.T) {
	e := newProjectEnv(t, "")
	repo := mkFolder(t, e.home, "d", "a", "b")
	e.trust(t, repo)
	if err := os.WriteFile(filepath.Join(e.data, "root"), []byte("code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run("project", "add", repo); code != 1 || !strings.Contains(errOut, "root") {
		t.Errorf("default name: code %d, stderr %q", code, errOut)
	}
	if _, errOut, code := run("project", "add", repo, "--name", "demo"); code != 0 {
		t.Errorf("--name must not read the root file: code %d, stderr %q", code, errOut)
	}
}

func TestReq001ProjectRootHasAHelpPage(t *testing.T) {
	out, errOut, code := run("project", "root", "--help")
	if code != 0 || errOut != "" || !strings.Contains(out, "ccl project root [path]") || !strings.Contains(out, "~/d") {
		t.Errorf("root page: code %d, stdout %q, stderr %q", code, out, errOut)
	}
	out, _, _ = run("project", "add", "--help")
	if !strings.Contains(out, "ccl project root") {
		t.Errorf("the add page must explain the default name:\n%s", out)
	}
}
