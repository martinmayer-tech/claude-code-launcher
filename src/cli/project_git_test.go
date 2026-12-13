package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

const (
	// gitCleanStatus is porcelain version 2 output for a clean branch.
	gitCleanStatus = "# branch.oid 0123456789abcdef0123456789abcdef01234567\n" +
		"# branch.head main\n" +
		"# branch.upstream origin/main\n" +
		"# branch.ab +0 -0\n"
	// gitChangeLine is one ordinary change entry.
	gitChangeLine = "1 .M N... 100644 100644 100644 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 README.md\n"
	// gitDirtyStatus is the clean output with one changed file.
	gitDirtyStatus = gitCleanStatus + gitChangeLine
)

// swapGitRun replaces the git runner for the test and restores it after.
func swapGitRun(t *testing.T, fn func(ctx context.Context, args []string) ([]byte, error)) {
	t.Helper()
	saved := gitRun
	gitRun = fn
	t.Cleanup(func() { gitRun = saved })
}

// gitFolderArg returns the folder that follows -C in the git arguments.
func gitFolderArg(args []string) string {
	for i, a := range args {
		if a == "-C" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// gitFake answers each folder from outs. It fails for any other folder,
// as git does for a folder with no repository.
func gitFake(outs map[string]string) func(context.Context, []string) ([]byte, error) {
	return func(_ context.Context, args []string) ([]byte, error) {
		out, ok := outs[gitFolderArg(args)]
		if !ok {
			return nil, errors.New("fatal: not a git repository")
		}
		return []byte(out), nil
	}
}

func TestReq001ParseGitStatusCleanBranch(t *testing.T) {
	got, ok := parseGitStatus([]byte(gitCleanStatus))
	if !ok || got != (tui.GitState{Branch: "main", Dirty: false}) {
		t.Fatalf("parseGitStatus = %+v, %v, want branch main and clean", got, ok)
	}
}

func TestReq001ParseGitStatusKeepsFullBranchName(t *testing.T) {
	out := "# branch.oid 0123456789abcdef0123456789abcdef01234567\n" +
		"# branch.head feat/0000119-project-rows-show-the-git-branch\n"
	got, ok := parseGitStatus([]byte(out))
	if !ok || got.Branch != "feat/0000119-project-rows-show-the-git-branch" || got.Dirty {
		t.Fatalf("parseGitStatus = %+v, %v, want the full branch name", got, ok)
	}
}

func TestReq001ParseGitStatusAnyChangeLineIsDirty(t *testing.T) {
	cases := []struct {
		name string
		line string
	}{
		{"ordinary change", gitChangeLine},
		{"rename or copy", "2 R. N... 100644 100644 100644 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 R100 new.go\told.go\n"},
		{"unmerged", "u UU N... 100644 100644 100644 100644 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 merge.go\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := parseGitStatus([]byte(gitCleanStatus + c.line))
			if !ok || got != (tui.GitState{Branch: "main", Dirty: true}) {
				t.Fatalf("parseGitStatus = %+v, %v, want branch main and dirty", got, ok)
			}
		})
	}
}

func TestReq001ParseGitStatusDetachedHeadUsesShortHash(t *testing.T) {
	out := "# branch.oid 89abcdef0123456789abcdef0123456789abcdef\n" +
		"# branch.head (detached)\n"
	got, ok := parseGitStatus([]byte(out))
	if !ok || got != (tui.GitState{Branch: "89abcde", Dirty: false}) {
		t.Fatalf("parseGitStatus = %+v, %v, want short hash 89abcde and clean", got, ok)
	}
}

func TestReq001ParseGitStatusNeedsBranchHeader(t *testing.T) {
	for _, out := range []string{"", gitChangeLine, "fatal: not a git repository\n"} {
		if got, ok := parseGitStatus([]byte(out)); ok {
			t.Errorf("parseGitStatus(%q) = %+v, want no branch", out, got)
		}
	}
}

func TestReq001GitStatusRunsWithFixedArgs(t *testing.T) {
	calls := make(chan []string, 1)
	swapGitRun(t, func(_ context.Context, args []string) ([]byte, error) {
		select {
		case calls <- args:
		default:
		}
		return []byte(gitCleanStatus), nil
	})
	tuiBackend{}.GitStates([]string{"/work/app"})
	want := "--no-optional-locks -c core.fsmonitor=false -C /work/app status --porcelain=v2 --branch --untracked-files=no"
	select {
	case args := <-calls:
		if got := strings.Join(args, " "); got != want {
			t.Fatalf("git args = %q, want %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("gitRun was not called")
	}
}

func TestReq001GitStatusDeadlineIsTwoSeconds(t *testing.T) {
	left := make(chan time.Duration, 1)
	swapGitRun(t, func(ctx context.Context, _ []string) ([]byte, error) {
		remaining := time.Duration(-1)
		if d, ok := ctx.Deadline(); ok {
			remaining = time.Until(d)
		}
		select {
		case left <- remaining:
		default:
		}
		return []byte(gitCleanStatus), nil
	})
	tuiBackend{}.GitStates([]string{"/work/app"})
	select {
	case got := <-left:
		if got <= 1500*time.Millisecond || got > 2*time.Second {
			t.Fatalf("time left on the git context = %v, want about 2 seconds", got)
		}
	case <-time.After(time.Second):
		t.Fatal("gitRun was not called")
	}
}

func TestReq001GitStatesReturnsBranchAndDirty(t *testing.T) {
	swapGitRun(t, gitFake(map[string]string{
		"/work/app": gitDirtyStatus,
		"/work/lib": gitCleanStatus,
	}))
	got := tuiBackend{}.GitStates([]string{"/work/app", "/work/lib"})
	if len(got) != 2 ||
		got["/work/app"] != (tui.GitState{Branch: "main", Dirty: true}) ||
		got["/work/lib"] != (tui.GitState{Branch: "main", Dirty: false}) {
		t.Fatalf("GitStates = %+v", got)
	}
}

func TestReq001GitStatesOmitsFailedFolders(t *testing.T) {
	swapGitRun(t, gitFake(map[string]string{
		"/work/app": gitCleanStatus,
		"/work/odd": gitChangeLine,
	}))
	got := tuiBackend{}.GitStates([]string{"/work/app", "/work/notrepo", "/work/odd"})
	if len(got) != 1 || got["/work/app"].Branch != "main" {
		t.Fatalf("GitStates = %+v, want only /work/app", got)
	}
}

func TestReq001GitStatesOmitsFolderPastDeadline(t *testing.T) {
	swapGitRun(t, func(ctx context.Context, args []string) ([]byte, error) {
		if gitFolderArg(args) != "/work/slow" {
			return []byte(gitCleanStatus), nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
			return []byte(gitCleanStatus), nil
		}
	})
	got := tuiBackend{}.GitStates([]string{"/work/fast", "/work/slow"})
	if _, ok := got["/work/slow"]; ok {
		t.Errorf("folder past the deadline has a branch: %+v", got["/work/slow"])
	}
	if _, ok := got["/work/fast"]; !ok {
		t.Errorf("fast folder missing from %+v", got)
	}
}

func TestReq001GitStatesReadsFoldersAtOnce(t *testing.T) {
	paths := []string{"/work/a", "/work/b", "/work/c"}
	var started atomic.Int32
	allStarted := make(chan struct{})
	swapGitRun(t, func(_ context.Context, _ []string) ([]byte, error) {
		if started.Add(1) == int32(len(paths)) {
			close(allStarted)
		}
		select {
		case <-allStarted:
			return []byte(gitCleanStatus), nil
		case <-time.After(3 * time.Second):
			return nil, errors.New("the reads did not overlap")
		}
	})
	got := tuiBackend{}.GitStates(paths)
	if len(got) != len(paths) {
		t.Fatalf("GitStates has %d branches, want %d: the reads ran one after another", len(got), len(paths))
	}
}

// addTwoProjects adds the folders app (dirty on main) and other (git fails)
// and returns their paths.
func addTwoProjects(t *testing.T) (appPath, otherPath string) {
	t.Helper()
	root := t.TempDir()
	appPath = gitRepo(t, root, "app")
	otherPath = gitRepo(t, root, "other")
	newProjectEnv(t, trustJSON(appPath, otherPath))
	for _, p := range []string{appPath, otherPath} {
		if _, errOut, code := run("project", "add", p); code != 0 {
			t.Fatalf("add %s: code %d, stderr %q", p, code, errOut)
		}
	}
	swapGitRun(t, gitFake(map[string]string{appPath: gitDirtyStatus}))
	return appPath, otherPath
}

func TestReq001ListShowsBranchColumn(t *testing.T) {
	appPath, otherPath := addTwoProjects(t)
	out, errOut, code := run("project", "list")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want a header and two rows: %q", len(lines), out)
	}
	rows := map[string]string{}
	for _, line := range lines[1:] {
		rows[strings.Fields(line)[0]] = line
	}
	header := lines[0]
	if got := strings.Join(strings.Fields(header), "|"); got != "NAME|BRANCH|PATH" {
		t.Fatalf("header fields = %q, want NAME|BRANCH|PATH", got)
	}
	app, other := rows["app"], rows["other"]
	if got := strings.Join(strings.Fields(app), "|"); got != "app|main*|"+appPath+"|remote-control|off" {
		t.Errorf("app row = %q", app)
	}
	if got := strings.Join(strings.Fields(other), "|"); got != "other|"+otherPath+"|remote-control|off" {
		t.Errorf("other row shows a branch: %q", other)
	}
	branchCol := strings.Index(header, "BRANCH")
	pathCol := strings.Index(header, "PATH")
	if strings.Index(app, "main*") != branchCol || strings.Index(app, appPath) != pathCol {
		t.Errorf("app row is not under the header columns: %q", app)
	}
	if strings.Index(other, otherPath) != pathCol {
		t.Errorf("other row is not under the PATH column: %q", other)
	}
}

func TestReq001ListJSONCarriesBranchAndDirty(t *testing.T) {
	appPath, otherPath := addTwoProjects(t)
	out, errOut, code := run("project", "list", "--json")
	var got struct {
		Projects []map[string]any `json:"projects"`
	}
	if code != 0 || errOut != "" || json.Unmarshal([]byte(out), &got) != nil || len(got.Projects) != 2 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
	byName := map[string]map[string]any{}
	for _, p := range got.Projects {
		for _, key := range []string{"name", "path", "remoteControl", "branch", "dirty"} {
			if _, ok := p[key]; !ok {
				t.Errorf("project %v has no %q key", p, key)
			}
		}
		byName[p["name"].(string)] = p
	}
	app := byName["app"]
	if app["path"] != appPath || app["branch"] != "main" || app["dirty"] != true {
		t.Errorf("app = %v", app)
	}
	other := byName["other"]
	if other["path"] != otherPath || other["branch"] != "" || other["dirty"] != false {
		t.Errorf("other = %v, want an empty branch and dirty false", other)
	}
}

func TestReq001ListEmptyHasNoBranchHeader(t *testing.T) {
	newProjectEnv(t, "")
	out, _, code := run("project", "list")
	if code != 0 || out != "no projects. Run ccl project add {path}.\n" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}
