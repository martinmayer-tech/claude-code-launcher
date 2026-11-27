package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

type openEnv struct {
	reg  *registry.Registry
	term *terminal.Fake
	data string
}

// newOpenEnv points the open command at fakes and a temporary registry.
func newOpenEnv(t *testing.T) *openEnv {
	t.Helper()
	e := &openEnv{
		reg:  registry.Open(t.TempDir()),
		term: &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
		data: t.TempDir(),
	}
	savedData := projectDataDir
	projectDataDir = func() (string, error) { return e.data, nil }
	t.Cleanup(func() { projectDataDir = savedData })
	saved := newOpener
	newOpener = func() (*sessions.Opener, error) {
		return &sessions.Opener{Terminal: e.term, Registry: e.reg}, nil
	}
	t.Cleanup(func() { newOpener = saved })
	return e
}

func TestReq001OpenJSONAndArgv(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "catalogue")
	seedProject(t, e.data, "catalogue", repo, false)
	out, errOut, code := run("open", "catalogue", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Name        string
		SessionID   string
		WindowID    string
		AwaitsTrust bool
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	if got.Name != "catalogue" || got.SessionID == "" || got.WindowID == "" || !got.AwaitsTrust {
		t.Fatalf("got %+v", got)
	}
	wins := e.term.Windows()
	if len(wins) != 1 {
		t.Fatalf("%d windows", len(wins))
	}
	body, err := os.ReadFile(wins[0].Launcher)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--session-id", got.SessionID, "--name", "catalogue"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("launcher lacks %q", want)
		}
	}
	if strings.Contains(string(body), "--remote-control") {
		t.Errorf("launcher holds --remote-control for a folder with no project:\n%s", body)
	}
	entries, _ := e.reg.List()
	if len(entries) != 1 || entries[0].Status != registry.StatusRunning {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq001OpenHumanTextSaysTrust(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "app")
	seedProject(t, e.data, "app", repo, false)
	out, _, code := run("open", "app")
	if code != 0 || !strings.Contains(out, "awaits folder trust") {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq001OpenNoGit(t *testing.T) {
	e := newOpenEnv(t)
	plain := t.TempDir()
	seedProject(t, e.data, "plain", plain, false)
	_, errOut, code := run("open", "plain")
	if code != 1 || !strings.Contains(errOut, ".git") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if len(e.term.Windows()) != 0 {
		t.Fatal("a window opened")
	}
}

func TestReq001OpenUnaddedRepoFailsAndNamesProjectAdd(t *testing.T) {
	e := newOpenEnv(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	gitRepo(t, filepath.Join(home, "d"), "catalogue")
	_, errOut, code := run("open", "catalogue")
	if code != 1 || !strings.Contains(errOut, "ccl project add") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if len(e.term.Windows()) != 0 {
		t.Fatal("a window opened")
	}
}

func TestReq001OpenFindsNoPrefixOrPath(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "catalogue")
	seedProject(t, e.data, "catalogue", repo, false)
	if _, _, code := run("open", "cat"); code != 1 {
		t.Fatalf("prefix: code %d, want 1", code)
	}
	for _, arg := range []string{repo, "./catalogue", "~/catalogue", "a..b/../x", "../x"} {
		if _, errOut, code := run("open", arg); code != 2 || !strings.Contains(errOut, "ccl project list") {
			t.Fatalf("%q: code %d, stderr %q", arg, code, errOut)
		}
	}
	if len(e.term.Windows()) != 0 {
		t.Fatal("a window opened")
	}
}

func TestReq002OpenNameFlag(t *testing.T) {
	e := newOpenEnv(t)
	repo := gitRepo(t, t.TempDir(), "app")
	seedProject(t, e.data, "app", repo, false)
	for _, args := range [][]string{{"open", "app"}, {"open", "app"}, {"open", "app", "--name", "work"}, {"open", "app", "--name=other"}} {
		if _, errOut, code := run(args...); code != 0 {
			t.Fatalf("%v: code %d, stderr %q", args, code, errOut)
		}
	}
	var names []string
	entries, _ := e.reg.List()
	for _, en := range entries {
		names = append(names, en.Name)
	}
	if got := strings.Join(names, ","); got != "app,app-2,other,work" {
		t.Fatalf("names %s", got)
	}
	if _, _, code := run("open", "app", "--name", "work"); code != 1 {
		t.Fatalf("taken name: code %d", code)
	}
	if _, _, code := run("open", "app", "--name", "a/b"); code != 2 {
		t.Fatalf("bad name: code %d", code)
	}
	if len(e.term.Windows()) != 4 {
		t.Fatalf("%d windows", len(e.term.Windows()))
	}
}

func TestReq001OpenUsage(t *testing.T) {
	newOpenEnv(t)
	for _, args := range [][]string{{"open"}, {"open", "a", "b"}, {"open", "a", "--name"}, {"open", "a", "--bogus"}, {"open", "../x"}} {
		if _, _, code := run(args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}
