package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

type projectEnv struct {
	home   string
	data   string
	term   *terminal.Fake
	opened int // calls to newOpener
}

// newProjectEnv points the project commands at a temporary home, a temporary
// data folder, and a fake terminal.
func newProjectEnv(t *testing.T, claudeJSON string) *projectEnv {
	t.Helper()
	e := &projectEnv{
		home: t.TempDir(),
		data: t.TempDir(),
		term: &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
	}
	if claudeJSON != "" {
		if err := os.WriteFile(projects.ClaudeJSONPath(e.home), []byte(claudeJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	savedHome, savedDir, savedOpener := projectHome, projectDataDir, newOpener
	projectHome = func() (string, error) { return e.home, nil }
	projectDataDir = func() (string, error) { return e.data, nil }
	newOpener = func() (*sessions.Opener, error) {
		e.opened++
		return &sessions.Opener{Terminal: e.term, Registry: registry.Open(e.data)}, nil
	}
	t.Cleanup(func() { projectHome, projectDataDir, newOpener = savedHome, savedDir, savedOpener })
	return e
}

func trustJSON(paths ...string) string {
	m := map[string]any{}
	for _, p := range paths {
		m[p] = map[string]any{"hasTrustDialogAccepted": true}
	}
	b, _ := json.Marshal(map[string]any{"projects": m})
	return string(b)
}

func TestReq001AddFailsForUntrustedFolderWithTrustedParent(t *testing.T) {
	root := t.TempDir()
	repo := gitRepo(t, root, "app")
	e := newProjectEnv(t, trustJSON(root))
	_, errOut, code := run("project", "add", repo)
	if code != 1 || !strings.Contains(errOut, repo) {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(e.data, "projects")); err == nil {
		t.Fatal("a failed add wrote the projects folder")
	}
	if len(e.term.Windows()) != 0 {
		t.Fatal("a failed add opened a window")
	}
}

func TestReq001AddFailsWithoutProjectsKey(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "app")
	e := newProjectEnv(t, `{"x":1}`)
	_, errOut, code := run("project", "add", repo)
	if code != 1 || !strings.Contains(errOut, projects.ClaudeJSONPath(e.home)) || !strings.Contains(errOut, `"projects"`) {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq001AddOpensNoWindow(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "app")
	e := newProjectEnv(t, trustJSON(repo))
	_, errOut, code := run("project", "add", repo)
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if e.opened != 0 || len(e.term.Windows()) != 0 {
		t.Errorf("add called the opener %d times and opened %d windows", e.opened, len(e.term.Windows()))
	}
	store, err := projectStore()
	if err != nil {
		t.Fatal(err)
	}
	if list, err := store.List(); err != nil || len(list) != 1 || list[0].Path != repo {
		t.Errorf("projects after add = %v, %v", list, err)
	}
}

func TestReq002AddPrintsTheNextCommand(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "demo")
	newProjectEnv(t, trustJSON(repo))
	out, _, code := run("project", "add", repo)
	want := "Added project demo (" + repo + "). Run 'ccl open demo' to start a session."
	if code != 0 || strings.TrimSpace(out) != want {
		t.Fatalf("code %d, stdout %q, want %q", code, out, want)
	}
}

func TestReq001AddJSONHoldsNameAndPathOnly(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "demo")
	newProjectEnv(t, trustJSON(repo))
	out, _, code := run("--json", "project", "add", repo)
	var got map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	if got["name"] != "demo" || got["path"] != repo || len(got) != 2 {
		t.Errorf("json = %v", got)
	}
}

func TestReq002AddThenListInNewCall(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "app")
	e := newProjectEnv(t, trustJSON(repo))
	out, errOut, code := run("project", "add", repo)
	if code != 0 || errOut != "" || !strings.Contains(out, "app") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
	if len(e.term.Windows()) != 0 {
		t.Fatalf("%d windows", len(e.term.Windows()))
	}
	out, _, code = run("project", "list")
	if code != 0 || !hasListRow(out, "app", repo, "remote-control", "off") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	out, _, code = run("project", "list", "--json")
	var got struct {
		Projects []projects.Project `json:"projects"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || len(got.Projects) != 1 || got.Projects[0].Path != repo {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq002AddNameFlagAndTakenName(t *testing.T) {
	root := t.TempDir()
	a := gitRepo(t, root, "a")
	b := gitRepo(t, root, "b")
	newProjectEnv(t, trustJSON(a, b))
	if _, errOut, code := run("project", "add", a, "--name", "shared"); code != 0 {
		t.Fatalf("stderr %q", errOut)
	}
	_, errOut, code := run("project", "add", b, "--name=shared")
	if code != 1 || !strings.Contains(errOut, "shared") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq002AddUsageErrors(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "app")
	newProjectEnv(t, trustJSON(repo))
	cases := [][]string{
		{"project", "bogus"},
		{"project", "add"},
		{"project", "add", repo, "extra"},
		{"project", "add", repo, "--name"},
		{"project", "add", repo, "--bogus"},
		{"project", "add", repo, "--name", "bad/name"},
		{"project", "list", "x"},
		{"project", "remove"},
		{"project", "remove", "../x"},
	}
	for _, c := range cases {
		if _, _, code := run(c...); code != 2 {
			t.Errorf("%v: code %d, want 2", c, code)
		}
	}
}

func TestReq002AddFailsForMissingFolder(t *testing.T) {
	newProjectEnv(t, trustJSON("/nowhere"))
	if _, _, code := run("project", "add", "/nowhere"); code != 1 {
		t.Fatalf("code %d", code)
	}
}

func TestReq002AddExpandsTilde(t *testing.T) {
	e := newProjectEnv(t, "")
	repo := gitRepo(t, e.home, "app")
	if err := os.WriteFile(projects.ClaudeJSONPath(e.home), []byte(trustJSON(repo)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := run("project", "add", "~/app"); code != 0 {
		t.Fatalf("stderr %q", errOut)
	}
}

func TestReq001AddOfNonGitFolderSavesProject(t *testing.T) {
	dir := t.TempDir()
	e := newProjectEnv(t, trustJSON(dir))
	_, errOut, code := run("project", "add", dir, "--name", "plain")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if out, _, _ := run("project", "list"); !strings.Contains(out, "plain") {
		t.Fatalf("project missing: %q", out)
	}
	if e.opened != 0 {
		t.Errorf("add called the opener %d times", e.opened)
	}
}

func TestReq003ListEmpty(t *testing.T) {
	newProjectEnv(t, "")
	out, _, code := run("project", "list")
	if code != 0 || !strings.Contains(out, "no projects") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	out, _, code = run("project", "list", "--json")
	if code != 0 || strings.TrimSpace(out) != `{"projects":[]}` {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq004RemoveKeepsRepo(t *testing.T) {
	repo := gitRepo(t, t.TempDir(), "app")
	newProjectEnv(t, trustJSON(repo))
	if _, errOut, code := run("project", "add", repo); code != 0 {
		t.Fatal(errOut)
	}
	if _, errOut, code := run("project", "remove", "app"); code != 0 {
		t.Fatal(errOut)
	}
	if _, err := os.Stat(repo); err != nil {
		t.Fatal("remove deleted the repo")
	}
	if out, _, _ := run("project", "list"); strings.Contains(out, "app") {
		t.Fatalf("project still listed: %q", out)
	}
	_, errOut, code := run("project", "remove", "app")
	if code != 1 || !strings.Contains(errOut, "ccl project list") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq002ProjectHomeAndDirErrors(t *testing.T) {
	newProjectEnv(t, "")
	projectHome = func() (string, error) { return "", os.ErrNotExist }
	if _, _, code := run("project", "add", "/x"); code != 1 {
		t.Fatalf("code %d", code)
	}
	projectDataDir = func() (string, error) { return "", os.ErrNotExist }
	for _, c := range [][]string{{"project", "list"}, {"project", "remove", "a"}} {
		if _, _, code := run(c...); code != 1 {
			t.Fatalf("%v: code %d", c, code)
		}
	}
}
