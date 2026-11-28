package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// stubProcs reports claude on every tty and the listed lines for All.
type stubProcs struct{ all []string }

func (s stubProcs) All() ([]string, error)       { return s.all, nil }
func (stubProcs) OnTTY(string) ([]string, error) { return []string{"claude"}, nil }

type resumeEnv struct {
	root, repo, data string
	reg              *registry.Registry
	term             *terminal.Fake
	procs            stubProcs
}

// newResumeEnv points the resume command at temporary folders and fakes.
func newResumeEnv(t *testing.T) *resumeEnv {
	t.Helper()
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	env := &resumeEnv{
		root: t.TempDir(),
		repo: repo,
		data: t.TempDir(),
		reg:  registry.Open(t.TempDir()),
		term: &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
	}
	savedRoot, savedNew, savedData := resumeRoot, newResumer, projectDataDir
	resumeRoot = func() string { return env.root }
	projectDataDir = func() (string, error) { return env.data, nil }
	newResumer = func() (*resume.Resumer, error) {
		return &resume.Resumer{Terminal: env.term, Registry: env.reg, Procs: env.procs, Sleep: func(time.Duration) {}}, nil
	}
	t.Cleanup(func() { resumeRoot, newResumer, projectDataDir = savedRoot, savedNew, savedData })
	return env
}

func (e *resumeEnv) transcript(t *testing.T, id, title string, age time.Duration) {
	t.Helper()
	dir := filepath.Join(e.root, "p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := `{"type":"user","cwd":"` + e.repo + `","entrypoint":"cli"}` + "\n" +
		`{"type":"custom-title","customTitle":"` + title + `"}` + "\n"
	p := filepath.Join(dir, id+".jsonl")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	mod := time.Now().Add(-age)
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func TestReq002ResumeListsSessions(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "old-1", "Older work", 2*time.Hour)
	env.transcript(t, "new-1", "Newer work", time.Minute)
	out, errOut, code := run("resume", env.repo)
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "new-1") || !strings.Contains(lines[0], "Newer work") || !strings.HasPrefix(lines[1], "old-1") {
		t.Fatalf("output %q", out)
	}
}

func TestReq002ResumeListJSON(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "new-1", "Newer work", time.Minute)
	out, _, code := run("--json", "resume", env.repo)
	var got struct {
		Repo     string `json:"repo"`
		Sessions []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("code %d, out %q, err %v", code, out, err)
	}
	if got.Repo != env.repo || len(got.Sessions) != 1 || got.Sessions[0].ID != "new-1" || got.Sessions[0].Title != "Newer work" {
		t.Fatalf("got %+v", got)
	}
}

func TestReq002ResumeEmptyList(t *testing.T) {
	env := newResumeEnv(t)
	out, _, code := run("resume", env.repo)
	if code != 0 || !strings.Contains(out, "No past sessions") || !strings.Contains(out, env.repo) {
		t.Fatalf("code %d, out %q", code, out)
	}
	out, _, code = run("--json", "resume", env.repo)
	if code != 0 || !strings.Contains(out, `"sessions":[]`) {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq002ResumeUsageErrors(t *testing.T) {
	env := newResumeEnv(t)
	cases := map[string][]string{
		"no repo":        {"resume"},
		"missing folder": {"resume", filepath.Join(env.repo, "absent")},
		"not a folder":   {"resume", writeTemp(t)},
		"too many":       {"resume", env.repo, "a", "b"},
		"unknown flag":   {"resume", env.repo, "--bogus"},
		"name no value":  {"resume", env.repo, "a", "--name"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, code := run(args...); code != 2 {
				t.Fatalf("code %d, want 2", code)
			}
		})
	}
}

func writeTemp(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReq003ResumeOpensWindow(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "abc-123", "Work", time.Minute)
	out, _, code := run("resume", env.repo, "abc", "--name", "api")
	if code != 0 || !strings.Contains(out, "abc-123") || !strings.Contains(out, "api") {
		t.Fatalf("code %d, out %q", code, out)
	}
	wins := env.term.Windows()
	if len(wins) != 1 {
		t.Fatalf("windows %v", wins)
	}
	script, err := os.ReadFile(wins[0].Launcher)
	if err != nil {
		t.Fatal(err)
	}
	want := "exec 'claude' '--resume' 'abc-123' '--name' 'api'"
	if !strings.Contains(string(script), want) || strings.Contains(string(script), "--remote-control") {
		t.Fatalf("launcher %q should hold %q and no --remote-control", script, want)
	}
	entries, _ := env.reg.List()
	if len(entries) != 1 || entries[0].SessionID != "abc-123" || entries[0].RepoPath != env.repo {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq003ResumeJSONAndNameFlagForms(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "abc-123", "Work", time.Minute)
	out, _, code := run("--json", "resume", "--name=web", env.repo, "abc-123")
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("code %d, out %q, err %v", code, out, err)
	}
	if got["name"] != "web" || got["sessionId"] != "abc-123" || got["windowId"] == "" {
		t.Fatalf("got %v", got)
	}
}

func TestReq003ResumeBadIDsExitTwo(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "abc-123", "One", time.Minute)
	env.transcript(t, "abc-456", "Two", time.Minute)
	out, errOut, code := run("resume", env.repo, "abc")
	if code != 2 || !strings.Contains(errOut, "abc-123") || !strings.Contains(errOut, "abc-456") {
		t.Fatalf("ambiguous: code %d, out %q, stderr %q", code, out, errOut)
	}
	for _, id := range []string{"has space", "nope"} {
		if _, _, code := run("resume", env.repo, id); code != 2 {
			t.Fatalf("%q: code %d, want 2", id, code)
		}
	}
	if n := len(env.term.Windows()); n != 0 {
		t.Fatalf("opened %d windows", n)
	}
}

func TestReq004ResumeOpenSessionExitsOne(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "abc-123", "Work", time.Minute)
	env.procs.all = []string{"claude --resume abc-123"}
	_, errOut, code := run("resume", env.repo, "abc-123")
	if code != 1 || !strings.Contains(errOut, "still open") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if n := len(env.term.Windows()); n != 0 {
		t.Fatalf("opened %d windows", n)
	}
}

func TestReq005ResumeFailureExitsOne(t *testing.T) {
	env := newResumeEnv(t)
	env.transcript(t, "abc-123", "Work", time.Minute)
	newResumer = func() (*resume.Resumer, error) {
		return &resume.Resumer{Terminal: env.term, Registry: env.reg, Procs: deadProcs{}, Sleep: func(time.Duration) {}}, nil
	}
	_, errOut, code := run("resume", env.repo, "abc-123")
	if code != 1 || !strings.Contains(errOut, "10 seconds") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

type deadProcs struct{}

func (deadProcs) All() ([]string, error)         { return nil, nil }
func (deadProcs) OnTTY(string) ([]string, error) { return []string{"-zsh"}, nil }

func TestReq003DefaultResumerBuilds(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	r, err := defaultResumer()
	if err != nil || r == nil || r.Terminal == nil || r.Registry == nil || r.Procs == nil {
		t.Fatalf("resumer %+v, err %v", r, err)
	}
}

func TestReq002ResumeExpandsHome(t *testing.T) {
	env := newResumeEnv(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, "proj"), 0o700); err != nil {
		t.Fatal(err)
	}
	out, _, code := run("resume", "~/proj")
	if code != 0 || !strings.Contains(out, "No past sessions") {
		t.Fatalf("code %d, out %q (root %s)", code, out, env.root)
	}
}

// resumeNameEnv adds a root of fake repos to a resume test environment.
func resumeNameEnv(t *testing.T, names ...string) (*resumeEnv, string) {
	t.Helper()
	env := newResumeEnv(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		gitRepo(t, root, n)
	}
	withRepoEnv(t, map[string]string{"CCL_ROOTS": root})
	return env, root
}

// nameTranscript writes a transcript whose folder is repo.
func nameTranscript(t *testing.T, env *resumeEnv, repo, id, title string) {
	t.Helper()
	env.repo = repo
	env.transcript(t, id, title, time.Minute)
}

func TestReq001ResumeNameListsSessions(t *testing.T) {
	env, root := resumeNameEnv(t, "alpha", "beta")
	nameTranscript(t, env, filepath.Join(root, "alpha"), "a-1", "Alpha work")
	nameTranscript(t, env, filepath.Join(root, "beta"), "b-1", "Beta work")
	out, errOut, code := run("resume", "alpha")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if !strings.Contains(out, "a-1") || strings.Contains(out, "b-1") {
		t.Fatalf("output %q", out)
	}
}

func TestReq001ResumeNamePrefixAndJSON(t *testing.T) {
	env, root := resumeNameEnv(t, "alpha")
	nameTranscript(t, env, filepath.Join(root, "alpha"), "a-1", "Alpha work")
	out, _, code := run("--json", "resume", "alp")
	if code != 0 || !strings.Contains(out, `"repo":"`+filepath.Join(root, "alpha")+`"`) {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq002ResumeNameAmbiguous(t *testing.T) {
	_, _ = resumeNameEnv(t, "alpha", "alto")
	out, errOut, code := run("resume", "al")
	if code == 0 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	if !strings.Contains(errOut, "alpha") || !strings.Contains(errOut, "alto") {
		t.Fatalf("stderr %q must name both candidates", errOut)
	}
}

func TestReq003ResumeNameNoMatch(t *testing.T) {
	_, _ = resumeNameEnv(t, "alpha")
	_, errOut, code := run("resume", "nope")
	if code == 0 || !strings.Contains(errOut, "no repo matches") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq003ResumeNameWithNoRepos(t *testing.T) {
	_, _ = resumeNameEnv(t)
	_, errOut, code := run("resume", "alpha")
	if code == 0 || !strings.Contains(errOut, "no repo matches") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq003ResumeInvalidNameIsUsageError(t *testing.T) {
	_, _ = resumeNameEnv(t, "alpha")
	_, errOut, code := run("resume", "bad name")
	if code != 2 || !strings.Contains(errOut, "invalid repo name") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq003ResumePathFormStillWorks(t *testing.T) {
	env, _ := resumeNameEnv(t, "alpha")
	env.transcript(t, "p-1", "Path work", time.Minute)
	out, errOut, code := run("resume", env.repo)
	if code != 0 || errOut != "" || !strings.Contains(out, "p-1") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}
