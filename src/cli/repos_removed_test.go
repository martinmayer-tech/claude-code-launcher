package cli

import (
	"strings"
	"testing"
)

func TestReq002ReposCommandIsGone(t *testing.T) {
	_, errOut, code := run("repos")
	if code == 0 || !strings.Contains(errOut, "repos") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	out, _, _ := run("--help")
	if strings.Contains(out, "ccl repos") || strings.Contains(out, "\n  repos") {
		t.Fatalf("help lists repos:\n%s", out)
	}
}

func TestReq002ProjectListReplacesRepos(t *testing.T) {
	e := newOpenEnv(t)
	a := gitRepo(t, t.TempDir(), "a")
	b := gitRepo(t, t.TempDir(), "b")
	seedProject(t, e.data, "a", a, false)
	seedProject(t, e.data, "b", b, false)
	out, _, code := run("project", "list")
	if code != 0 || !hasListRow(out, "a", a, "remote-control", "off") || !hasListRow(out, "b", b, "remote-control", "off") {
		t.Fatalf("code %d, out %q", code, out)
	}
}
