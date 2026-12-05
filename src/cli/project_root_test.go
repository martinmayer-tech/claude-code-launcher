package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mkdirAll makes a folder from the parts and returns its path.
func mkdirAll(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

// rootEnv is a project environment whose home holds trusted folders.
func rootEnv(t *testing.T, folders ...string) (*projectEnv, []string) {
	t.Helper()
	e := newProjectEnv(t, "")
	paths := make([]string, len(folders))
	for i, f := range folders {
		paths[i] = mkdirAll(t, e.home, f)
	}
	writeClaudeJSON(t, e, paths...)
	return e, paths
}

func writeClaudeJSON(t *testing.T, e *projectEnv, paths ...string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(e.home, ".claude.json"), []byte(trustJSON(paths...)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReq001RootPrintsTheDefault(t *testing.T) {
	e := newProjectEnv(t, "")
	out, errOut, code := run("project", "root")
	if want := filepath.Join(e.home, "d"); code != 0 || errOut != "" || strings.TrimSpace(out) != want {
		t.Fatalf("code %d, out %q, stderr %q, want %q", code, out, errOut, want)
	}
}

func TestReq001RootSetsAFolderAndReadsItBack(t *testing.T) {
	e := newProjectEnv(t, "")
	code1 := mkdirAll(t, e.home, "code")
	out, errOut, code := run("project", "root", "~/code")
	if code != 0 || errOut != "" || !strings.Contains(out, code1) {
		t.Fatalf("set: code %d, out %q, stderr %q", code, out, errOut)
	}
	out, _, code = run("project", "root", "--json")
	var got map[string]string
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || got["root"] != code1 {
		t.Fatalf("read: code %d, out %q, err %v", code, out, err)
	}
}

func TestReq001RootRefusesBadInput(t *testing.T) {
	e := newProjectEnv(t, "")
	file := filepath.Join(e.home, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		args []string
		code int
	}{
		{[]string{filepath.Join(e.home, "absent")}, 1},
		{[]string{file}, 1},
		{[]string{""}, 2},
		{[]string{"--other"}, 2},
		{[]string{e.home, e.home}, 2},
	}
	for _, c := range cases {
		_, errOut, code := run(append([]string{"project", "root"}, c.args...)...)
		if code != c.code || errOut == "" {
			t.Errorf("%q: code %d, stderr %q", c.args, code, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(e.data, "root")); err == nil {
		t.Error("a failed set wrote the root file")
	}
}

func TestReq002AddNamesAFolderAfterItsPath(t *testing.T) {
	_, paths := rootEnv(t, "d/ravintio/zero", "d/solo", "elsewhere/app")
	for i, want := range []string{"ravintio-zero", "solo", "app"} {
		out, errOut, code := run("project", "add", paths[i])
		if code != 0 || !strings.Contains(out, "Added project "+want+" ") {
			t.Errorf("%s: code %d, out %q, stderr %q", paths[i], code, out, errOut)
		}
	}
}

func TestReq002AddFollowsTheSetRootAndTheNameFlag(t *testing.T) {
	e, paths := rootEnv(t, "code/acme/api", "code/acme/web")
	if _, errOut, code := run("project", "root", filepath.Join(e.home, "code")); code != 0 {
		t.Fatal(errOut)
	}
	if out, errOut, code := run("project", "add", paths[0]); code != 0 || !strings.Contains(out, "Added project acme-api ") {
		t.Errorf("set root: code %d, out %q, stderr %q", code, out, errOut)
	}
	if out, errOut, code := run("project", "add", paths[1], "--name", "demo"); code != 0 || !strings.Contains(out, "Added project demo ") {
		t.Errorf("--name: code %d, out %q, stderr %q", code, out, errOut)
	}
}

func TestReq002AddPointsToNameForABadJoinedName(t *testing.T) {
	_, paths := rootEnv(t, "d/my repo/app")
	_, errOut, code := run("project", "add", paths[0])
	if code != 2 || !strings.Contains(errOut, `"my repo-app"`) || !strings.Contains(errOut, "--name") {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
}
