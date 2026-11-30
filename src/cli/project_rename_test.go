package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
)

// twoProjects adds the projects alpha and beta to a fresh environment.
func twoProjects(t *testing.T) (*projectEnv, string, string) {
	t.Helper()
	root := t.TempDir()
	alpha, beta := gitRepo(t, root, "alpha"), gitRepo(t, root, "beta")
	e := newProjectEnv(t, trustJSON(alpha, beta))
	for _, p := range []string{alpha, beta} {
		if _, errOut, code := run("project", "add", p); code != 0 {
			t.Fatalf("add %s: %d %s", p, code, errOut)
		}
	}
	return e, alpha, beta
}

// hasListed reports whether a line of the project list starts with name.
func hasListed(list, name string) bool {
	for _, l := range strings.Split(list, "\n") {
		if strings.HasPrefix(l, name+"  ") {
			return true
		}
	}
	return false
}

func TestReq005RenameCommandRenamesInPlace(t *testing.T) {
	_, alpha, _ := twoProjects(t)
	if _, _, code := run("project", "set", "alpha", "remote-control", "on"); code != 0 {
		t.Fatal("set failed")
	}
	out, errOut, code := run("project", "rename", "alpha", "gamma")
	if code != 0 || errOut != "" || strings.TrimSpace(out) != "Renamed project alpha to gamma." {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
	list, _, _ := run("project", "list")
	if !strings.Contains(list, "gamma  "+alpha+"  remote-control on") || hasListed(list, "alpha") {
		t.Errorf("list after rename:\n%s", list)
	}
}

func TestReq005RenameJSON(t *testing.T) {
	twoProjects(t)
	out, _, code := run("--json", "project", "rename", "alpha", "gamma")
	var got map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	if got["renamed"] != "alpha" || got["name"] != "gamma" || len(got) != 2 {
		t.Errorf("json = %v", got)
	}
}

func TestReq005RenameErrors(t *testing.T) {
	twoProjects(t)
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"project", "rename", "alpha", "beta"}, 1, "project exists"},
		{[]string{"project", "rename", "zz", "gamma"}, 1, "ccl project list"},
		{[]string{"project", "rename", "alpha", "bad name"}, 2, "invalid project name"},
		{[]string{"project", "rename", "alpha"}, 2, "usage: ccl project rename {old} {new}"},
		{[]string{"project", "rename", "a", "b", "c"}, 2, "usage: ccl project rename {old} {new}"},
	}
	for _, c := range cases {
		_, errOut, code := run(c.args...)
		if code != c.code || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: code %d, stderr %q, want code %d and %q", c.args, code, errOut, c.code, c.want)
		}
	}
	list, _, _ := run("project", "list")
	if !hasListed(list, "alpha") || !hasListed(list, "beta") {
		t.Errorf("an error changed the list:\n%s", list)
	}
}

func TestReq005RenamePageAndUsageLists(t *testing.T) {
	page, errOut, code := run("project", "rename", "--help")
	if code != 0 || errOut != "" || !strings.Contains(page, "ccl project rename {old} {new}") {
		t.Fatalf("code %d, stderr %q, page:\n%s", code, errOut, page)
	}
	top, _, _ := run("project")
	if !strings.Contains(top, "ccl project rename {old} {new}") {
		t.Errorf("the project page lacks the rename line:\n%s", top)
	}
	_, errOut, code = run("project", "nope")
	if code != 2 || !strings.Contains(errOut, "rename") {
		t.Errorf("the project usage line lacks rename: %q", errOut)
	}
}

func TestReq005BackendAddsAProject(t *testing.T) {
	root := t.TempDir()
	repo := gitRepo(t, root, "demo")
	e := newProjectEnv(t, trustJSON(repo))
	text, err := tuiBackend{}.AddProject(repo, "demo")
	if err != nil || text != "Added project demo ("+repo+"). Run 'ccl open demo' to start a session." {
		t.Fatalf("text %q, err %v", text, err)
	}
	if e.opened != 0 || len(e.term.Windows()) != 0 {
		t.Error("the backend add opened a window")
	}
	if _, err := (tuiBackend{}).AddProject(repo, "demo"); err == nil || !strings.Contains(err.Error(), "project exists") {
		t.Errorf("a second add must fail with exists: %v", err)
	}
	if _, err := (tuiBackend{}).AddProject(repo, "bad name"); err == nil || !strings.Contains(err.Error(), "invalid project name") {
		t.Errorf("a bad name must fail: %v", err)
	}
	if _, err := (tuiBackend{}).AddProject(filepath.Join(root, "missing"), "x"); err == nil {
		t.Error("a missing folder must fail")
	}
}

func TestReq005BackendAddRefusesAnUntrustedFolder(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "app")
	newProjectEnv(t, trustJSON())
	if _, err := (tuiBackend{}).AddProject(repo, "app"); err == nil {
		t.Fatal("an untrusted folder was added")
	}
	store, _ := projectStore()
	if list, _ := store.List(); len(list) != 0 {
		t.Errorf("the failed add saved %v", list)
	}
}

func TestReq005BackendAddExpandsTheHomeFolder(t *testing.T) {
	e := newProjectEnv(t, "")
	dir := filepath.Join(e.home, "code")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(projects.ClaudeJSONPath(e.home), []byte(trustJSON(dir)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (tuiBackend{}).AddProject("~/code", "code"); err != nil {
		t.Fatalf("a ~/ path must resolve: %v", err)
	}
}

func TestReq005BackendRemovesRenamesAndSetsRemoteControl(t *testing.T) {
	_, alpha, _ := twoProjects(t)
	b := tuiBackend{}
	text, err := b.SetRemoteControl("alpha", true)
	if err != nil || !strings.Contains(text, "alpha") || !strings.Contains(text, "on") {
		t.Fatalf("text %q, err %v", text, err)
	}
	if got, _ := b.Projects(); !got[0].RemoteControl {
		t.Errorf("the setting did not stick: %+v", got)
	}
	if text, err = b.RenameProject("alpha", "gamma"); err != nil || text != "Renamed project alpha to gamma." {
		t.Fatalf("text %q, err %v", text, err)
	}
	if text, err = b.RemoveProject("beta"); err != nil || !strings.Contains(text, "Removed project beta") {
		t.Fatalf("text %q, err %v", text, err)
	}
	got, _ := b.Projects()
	if len(got) != 1 || got[0].Name != "gamma" || got[0].Path != alpha || !got[0].RemoteControl {
		t.Errorf("projects = %+v", got)
	}
	for _, err := range []error{
		func() error { _, e := b.RemoveProject("zz"); return e }(),
		func() error { _, e := b.RenameProject("zz", "x"); return e }(),
		func() error { _, e := b.SetRemoteControl("zz", true); return e }(),
	} {
		if err == nil || !strings.Contains(err.Error(), "no such project") {
			t.Errorf("an unknown project must fail: %v", err)
		}
	}
}
