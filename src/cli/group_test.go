package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newGroupEnv seeds the projects a and c in a temporary data folder.
func newGroupEnv(t *testing.T) *openEnv {
	t.Helper()
	e := newOpenEnv(t)
	root := t.TempDir()
	for _, n := range []string{"a", "c"} {
		seedProject(t, e.data, n, gitRepo(t, root, n), false)
	}
	return e
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()
	out, errOut, code := run(args...)
	if code != 0 || errOut != "" {
		t.Fatalf("%v: code %d, stderr %q", args, code, errOut)
	}
	return out
}

func TestReq002GroupRoundTrip(t *testing.T) {
	newGroupEnv(t)
	if out := mustRun(t, "group", "list"); !strings.Contains(out, "ccl group add") {
		t.Errorf("empty list %q", out)
	}
	if out := mustRun(t, "group", "list", "--json"); out != "{\"groups\":[]}\n" {
		t.Errorf("empty json %q", out)
	}
	if out := mustRun(t, "group", "add", "work", "c", "a"); out != "Added group work (c, a). Run 'ccl open --group work' to open it.\n" {
		t.Errorf("add %q", out)
	}
	if out := mustRun(t, "group", "list"); out != "work  c, a\n" {
		t.Errorf("list %q", out)
	}
	if out := mustRun(t, "group", "list", "--json"); out != `{"groups":[{"name":"work","projects":["c","a"]}]}`+"\n" {
		t.Errorf("json %q", out)
	}
	if out := mustRun(t, "group", "remove", "work"); out != "Removed group work. The projects stay.\n" {
		t.Errorf("remove %q", out)
	}
	if out := mustRun(t, "group", "list", "--json"); out != "{\"groups\":[]}\n" {
		t.Errorf("after remove %q", out)
	}
}

func TestReq002GroupListShowsAnEmptyGroup(t *testing.T) {
	newGroupEnv(t)
	mustRun(t, "group", "add", "solo", "a")
	mustRun(t, "project", "remove", "a")
	if out := mustRun(t, "group", "list"); out != "solo  (no projects)\n" {
		t.Errorf("list %q", out)
	}
	if out := mustRun(t, "group", "list", "--json"); !strings.Contains(out, `"projects":[]`) {
		t.Errorf("json %q", out)
	}
}

func TestReq002GroupErrors(t *testing.T) {
	e := newGroupEnv(t)
	mustRun(t, "group", "add", "work", "a")
	_, errOut, code := run("group", "add", "work", "x", "y")
	if code != 1 {
		t.Errorf("taken and unknown: code %d", code)
	}
	for _, want := range []string{`"work"`, `"x"`, `"y"`, "ccl project list"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr lacks %s: %q", want, errOut)
		}
	}
	for _, args := range [][]string{{"group", "remove", "nope"}} {
		if _, errOut, code := run(args...); code != 1 || !strings.Contains(errOut, "ccl group list") {
			t.Errorf("%v: code %d, stderr %q", args, code, errOut)
		}
	}
	for _, args := range [][]string{
		{"group", "add"},
		{"group", "add", "g"},
		{"group", "add", "a/b", "a"},
		{"group", "add", "g", "../x"},
		{"group", "list", "x"},
		{"group", "remove"},
		{"group", "remove", "a", "b"},
		{"group", "remove", "../x"},
		{"group", "bogus"},
	} {
		if _, errOut, code := run(args...); code != 2 || !strings.Contains(errOut, "ccl group --help") {
			t.Errorf("%v: code %d, stderr %q", args, code, errOut)
		}
	}
	files, err := os.ReadDir(filepath.Join(e.data, "groups"))
	if err != nil || len(files) != 1 {
		t.Errorf("group files %v, %v", files, err)
	}
}

func TestReq002GroupHelpPages(t *testing.T) {
	page := mustRun(t, "group")
	if !strings.Contains(page, "ccl group add {group} {project}...") {
		t.Errorf("group page %q", page)
	}
	for _, sub := range []string{"add", "list", "remove"} {
		a := mustRun(t, "group", sub, "--help")
		if b := mustRun(t, "help", "group", sub); a != b || !strings.Contains(a, "ccl group "+sub) {
			t.Errorf("group %s page %q", sub, a)
		}
	}
}
