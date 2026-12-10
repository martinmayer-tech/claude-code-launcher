package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func launcherDirs(t *testing.T, e *openEnv) []string {
	t.Helper()
	var out []string
	for _, w := range e.term.Windows() {
		body, err := os.ReadFile(w.Launcher)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(body))
	}
	return out
}

func TestReq003OpenGroupOpensOneWindowPerProjectInOrder(t *testing.T) {
	e := newOpenEnv(t)
	root := t.TempDir()
	first, second := gitRepo(t, root, "zeta"), gitRepo(t, root, "alpha")
	seedProject(t, e.data, "zeta", first, false)
	seedProject(t, e.data, "alpha", second, true)
	mustRun(t, "group", "add", "work", "zeta", "alpha")
	out := mustRun(t, "open", "--group", "work")
	if strings.Count(out, "Opened session") != 2 || strings.Index(out, "zeta") > strings.Index(out, "alpha") {
		t.Errorf("out %q", out)
	}
	bodies := launcherDirs(t, e)
	if len(bodies) != 2 {
		t.Fatalf("%d windows", len(bodies))
	}
	if !strings.Contains(bodies[0], first) || !strings.Contains(bodies[1], second) {
		t.Errorf("wrong folders or order:\n%v", bodies)
	}
	if strings.Contains(bodies[0], "--remote-control") || !strings.Contains(bodies[1], "--remote-control") {
		t.Errorf("each window should follow its project's setting:\n%v", bodies)
	}
}

func TestReq003OpenGroupKeepsGoingAfterAFailure(t *testing.T) {
	e := newOpenEnv(t)
	root := t.TempDir()
	good := gitRepo(t, root, "good")
	seedProject(t, e.data, "plain", t.TempDir(), false) // no .git, so the open fails
	seedProject(t, e.data, "good", good, false)
	mustRun(t, "group", "add", "work", "plain", "good")
	out, errOut, code := run("open", "--group=work")
	if code != 1 || !strings.Contains(errOut, "ccl: plain: ") || !strings.Contains(out, "Opened session good") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
	if len(e.term.Windows()) != 1 {
		t.Fatalf("%d windows", len(e.term.Windows()))
	}
	out, errOut, code = run("open", "--group", "work", "--json")
	var got struct {
		Group    string
		Sessions []struct{ Project, Name, SessionID, WindowID string }
		Failures []struct{ Project, Error string }
	}
	if code != 1 || errOut != "" || json.Unmarshal([]byte(out), &got) != nil {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
	if got.Group != "work" || len(got.Sessions) != 1 || got.Sessions[0].Project != "good" || got.Sessions[0].SessionID == "" ||
		len(got.Failures) != 1 || got.Failures[0].Project != "plain" || got.Failures[0].Error == "" {
		t.Errorf("got %+v", got)
	}
}

func TestReq003OpenGroupFailsForNoSuchOrEmptyGroup(t *testing.T) {
	e := newOpenEnv(t)
	seedProject(t, e.data, "a", gitRepo(t, t.TempDir(), "a"), false)
	mustRun(t, "group", "add", "solo", "a")
	mustRun(t, "project", "remove", "a")
	for group, want := range map[string]string{"nope": "ccl group list", "solo": "has no projects"} {
		if _, errOut, code := run("open", "--group", group); code != 1 || !strings.Contains(errOut, want) {
			t.Errorf("%s: code %d, stderr %q", group, code, errOut)
		}
	}
	if len(e.term.Windows()) != 0 {
		t.Fatal("a window opened")
	}
}

func TestReq003OpenGroupUsageErrors(t *testing.T) {
	e := newOpenEnv(t)
	for _, args := range [][]string{
		{"open", "--group"},
		{"open", "--group="},
		{"open", "--group", "../x"},
		{"open", "--group", "g", "--name", "n"},
		{"open", "--group", "g", "--name="},
		{"open", "a", "--group", "g"},
	} {
		if _, _, code := run(args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
	if len(e.term.Windows()) != 0 {
		t.Fatal("a window opened")
	}
	if page := mustRun(t, "open", "--help"); !strings.Contains(page, "ccl open --group {group}") {
		t.Errorf("page %q", page)
	}
}
