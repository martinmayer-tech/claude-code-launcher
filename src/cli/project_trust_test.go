package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

// trustingTerminal wraps the fake terminal. When trustOnOpen is set, an Open
// call writes the trust flag, as Claude Code does after the human accepts.
type trustingTerminal struct {
	*terminal.Fake
	claudeJSON  string
	trustOnOpen bool
	requests    []terminal.OpenRequest
}

func (t *trustingTerminal) Open(ctx context.Context, req terminal.OpenRequest) (terminal.Window, error) {
	t.requests = append(t.requests, req)
	w, err := t.Fake.Open(ctx, req)
	if err == nil && t.trustOnOpen {
		err = os.WriteFile(t.claudeJSON, []byte(trustJSON(req.Dir)), 0o600)
	}
	return w, err
}

// trustEnv sets up an untrusted folder, a fake terminal, a short wait, and an
// answer on standard input. isTTY decides whether both streams read as terminals.
func trustEnv(t *testing.T, answer string, trustOnOpen, isTTY bool) (*projectEnv, *trustingTerminal, string) {
	t.Helper()
	repo := gitRepo(t, t.TempDir(), "app")
	e := newProjectEnv(t, `{"projects":{}}`)
	tt := &trustingTerminal{Fake: e.term, claudeJSON: projects.ClaudeJSONPath(e.home), trustOnOpen: trustOnOpen}
	savedTerm, savedIn, savedOut, savedStdin := newTrustTerminal, trustInput, stdoutIsTerminal, stdinIsTerminal
	savedPoll, savedWait := trustPollEvery, trustWaitFor
	newTrustTerminal = func() (terminal.Terminal, error) { return tt, nil }
	trustInput = strings.NewReader(answer)
	stdoutIsTerminal = func(any) bool { return isTTY }
	stdinIsTerminal = func() bool { return isTTY }
	trustPollEvery, trustWaitFor = time.Millisecond, 30*time.Millisecond
	t.Cleanup(func() {
		newTrustTerminal, trustInput, stdoutIsTerminal, stdinIsTerminal = savedTerm, savedIn, savedOut, savedStdin
		trustPollEvery, trustWaitFor = savedPoll, savedWait
	})
	return e, tt, repo
}

func projectCount(t *testing.T) int {
	t.Helper()
	store, err := projectStore()
	if err != nil {
		t.Fatal(err)
	}
	list, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	return len(list)
}

func TestReq001TrustOfferAddsAfterTheWindowMakesTheFolderTrusted(t *testing.T) {
	e, tt, repo := trustEnv(t, "y\n", true, true)
	out, errOut, code := run("project", "add", repo)
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if !strings.Contains(out, "Open Claude Code in "+repo+" to accept the trust prompt? [y/N]") || !strings.Contains(out, "Added project app") {
		t.Errorf("stdout = %q", out)
	}
	if len(tt.requests) != 1 || tt.requests[0].Command != "claude" || tt.requests[0].Dir != repo || tt.requests[0].Name != "trust-app" {
		t.Errorf("open requests = %+v", tt.requests)
	}
	if projectCount(t) != 1 {
		t.Error("the add did not save the project")
	}
	if _, err := os.Stat(filepath.Join(e.data, "sessions.json")); err == nil {
		t.Error("the trust window became a registry entry")
	}
}

func TestReq001TrustOfferFailsWhenTheFolderNeverTurnsTrusted(t *testing.T) {
	_, tt, repo := trustEnv(t, "yes\n", false, true)
	_, errOut, code := run("project", "add", repo)
	if code != 1 || !strings.Contains(errOut, repo) || !errors.Is(errorOf(t, repo), projects.ErrNotTrusted) {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if len(tt.requests) != 1 || projectCount(t) != 0 {
		t.Errorf("requests %d, projects %d", len(tt.requests), projectCount(t))
	}
}

// errorOf reads the trust error for folder from the real check.
func errorOf(t *testing.T, folder string) error {
	t.Helper()
	home, _ := projectHome()
	return projects.CheckTrusted(projects.ClaudeJSONPath(home), folder)
}

func TestReq001TrustOfferOpensNoWindowWithoutYesJSONOrTerminal(t *testing.T) {
	cases := []struct {
		name   string
		answer string
		tty    bool
		args   []string
	}{
		{"no", "n\n", true, []string{"project", "add"}},
		{"empty", "", true, []string{"project", "add"}},
		{"json", "y\n", true, []string{"--json", "project", "add"}},
		{"no terminal", "y\n", false, []string{"project", "add"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, tt, repo := trustEnv(t, c.answer, true, c.tty)
			out, errOut, code := run(append(c.args, repo)...)
			if code != 1 || !strings.Contains(errOut, repo) {
				t.Fatalf("code %d, stderr %q", code, errOut)
			}
			if len(tt.requests) != 0 || len(tt.Windows()) != 0 || projectCount(t) != 0 {
				t.Errorf("requests %d, windows %d, projects %d", len(tt.requests), len(tt.Windows()), projectCount(t))
			}
			if c.name == "json" || c.name == "no terminal" {
				if strings.Contains(out, "Open Claude Code") {
					t.Errorf("asked a question: %q", out)
				}
			}
		})
	}
}

func TestReq002BackendAddAfterTrustOpensTheWindowAndAdds(t *testing.T) {
	_, tt, repo := trustEnv(t, "", true, false)
	text, err := tuiBackend{}.AddProjectAfterTrust(repo, "")
	if err != nil || !strings.Contains(text, "Added project app") {
		t.Fatalf("text %q, err %v", text, err)
	}
	if len(tt.requests) != 1 || projectCount(t) != 1 {
		t.Errorf("requests %d, projects %d", len(tt.requests), projectCount(t))
	}
}

func TestReq002BackendAddAfterTrustTimesOutAndNamesTheFolder(t *testing.T) {
	_, _, repo := trustEnv(t, "", false, false)
	_, err := tuiBackend{}.AddProjectAfterTrust(repo, "")
	if !errors.Is(err, projects.ErrNotTrusted) || !strings.Contains(err.Error(), repo) {
		t.Fatalf("err = %v", err)
	}
}

func TestReq002BackendAddProjectWrapsTheTUITrustError(t *testing.T) {
	_, _, repo := trustEnv(t, "", false, false)
	_, err := tuiBackend{}.AddProject(repo, "")
	if !errors.Is(err, tui.ErrNotTrusted) || !errors.Is(err, projects.ErrNotTrusted) {
		t.Fatalf("err = %v", err)
	}
}
