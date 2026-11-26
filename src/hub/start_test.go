package hub

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const fixedID = "11111111-2222-4333-8444-555555555555"

// procs fakes the process table. A tty in running holds a claude process.
type procs struct {
	running map[string]bool
	err     error
}

func (p *procs) OnTTY(tty string) ([]string, error) {
	if p.err != nil {
		return nil, p.err
	}
	if p.running[tty] {
		return []string{"claude --name hub"}, nil
	}
	return []string{"-zsh"}, nil
}

type env struct {
	dir  string
	reg  *registry.Registry
	term *terminal.Fake
	proc *procs
	st   *Starter
}

func newEnv(t *testing.T) *env {
	t.Helper()
	root := t.TempDir()
	e := &env{
		dir:  filepath.Join(root, "hub"),
		reg:  registry.Open(filepath.Join(root, "reg")),
		term: &terminal.Fake{Dir: filepath.Join(root, "launchers")},
		proc: &procs{running: map[string]bool{}},
	}
	e.st = &Starter{
		Terminal: e.term, Registry: e.reg, Procs: e.proc, Dir: e.dir,
		StatusFile: filepath.Join(root, "update.json"),
		NewID:      func() string { return fixedID },
	}
	return e
}

func launcher(t *testing.T, w terminal.Window) string {
	t.Helper()
	body, err := os.ReadFile(w.Launcher)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestReq002ArgvAndEntry(t *testing.T) {
	e := newEnv(t)
	res, err := e.st.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Name != "hub" || res.SessionID != fixedID || res.Window.ID == "" || res.Resumed || res.AlreadyRunning {
		t.Fatalf("result %+v", res)
	}
	body := launcher(t, res.Window)
	for _, want := range []string{"claude", "--session-id", fixedID, "--name", "hub", "--remote-control", "Launcher", e.dir} {
		if !strings.Contains(body, want) {
			t.Errorf("launcher lacks %q:\n%s", want, body)
		}
	}
	entries, err := e.reg.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("%d entries", len(entries))
	}
	got := entries[0]
	if got.Name != "hub" || !got.Hub || got.Status != registry.StatusRunning || got.RepoPath != e.dir ||
		got.SessionID != fixedID || got.WindowID != res.Window.ID || got.TTY != res.Window.TTY {
		t.Fatalf("entry %+v", got)
	}
	if _, err := os.Stat(filepath.Join(e.dir, ".claude", "settings.json")); err != nil {
		t.Fatalf("hub folder not written: %v", err)
	}
}

// corruptRegistry makes the registry reject a write by holding a corrupt file.
func corruptRegistry(t *testing.T, e *env) {
	t.Helper()
	dir := filepath.Join(filepath.Dir(e.dir), "reg")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sessions.json"), []byte(`{"version":99,"sessions":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReq002FailedWriteClosesWindow(t *testing.T) {
	e := newEnv(t)
	e.st.beforeAdd = func() { corruptRegistry(t, e) }
	if _, err := e.st.Start(context.Background()); err == nil {
		t.Fatal("Start returned no error")
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows open", n)
	}
}

func TestReq002NameClash(t *testing.T) {
	e := newEnv(t)
	if err := e.reg.Add(registry.Entry{Name: "hub", RepoPath: "/r", SessionID: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.Start(context.Background()); !errors.Is(err, ErrNameInUse) {
		t.Fatalf("err %v", err)
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows open", n)
	}
}

func TestReq002OpenError(t *testing.T) {
	e := newEnv(t)
	e.st.Dir = filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(e.st.Dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.Start(context.Background()); err == nil {
		t.Fatal("Start returned no error")
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows open", n)
	}
}

func TestReq003SecondCallOpensNothing(t *testing.T) {
	e := newEnv(t)
	first, err := e.st.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	e.proc.running[first.Window.TTY] = true
	second, err := e.st.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !second.AlreadyRunning || second.SessionID != fixedID || second.Window.ID != first.Window.ID {
		t.Fatalf("second %+v", second)
	}
	if n := len(e.term.Windows()); n != 1 {
		t.Fatalf("%d windows open", n)
	}
	entries, err := e.reg.List()
	if err != nil || len(entries) != 1 || !entries[0].Hub {
		t.Fatalf("entries %+v, err %v", entries, err)
	}
}

func TestReq003RaceLoserClosesWindow(t *testing.T) {
	e := newEnv(t)
	e.st.beforeAdd = func() {
		if err := e.reg.Add(registry.Entry{Name: "hub", Hub: true, SessionID: "other", TTY: "/dev/ttys900"}); err != nil {
			t.Error(err)
		}
	}
	res, err := e.st.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !res.AlreadyRunning {
		t.Fatalf("result %+v", res)
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows open", n)
	}
}

func TestReq003ProcessListError(t *testing.T) {
	e := newEnv(t)
	if err := e.reg.Add(registry.Entry{Name: "hub", Hub: true, SessionID: "x", TTY: "/dev/ttys5"}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("ps failed")
	e.proc.err = want
	if _, err := e.st.Start(context.Background()); !errors.Is(err, want) {
		t.Fatalf("err %v", err)
	}
}

func TestReq004ResumeArgv(t *testing.T) {
	e := newEnv(t)
	old := registry.Entry{Name: "hub", Hub: true, RepoPath: e.dir, SessionID: "99999999-2222-4333-8444-555555555555", WindowID: "9", TTY: "/dev/ttys009", Status: registry.StatusExited}
	if err := e.reg.Add(old); err != nil {
		t.Fatal(err)
	}
	res, err := e.st.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !res.Resumed || res.SessionID != old.SessionID {
		t.Fatalf("result %+v", res)
	}
	body := launcher(t, res.Window)
	if !strings.Contains(body, "--resume") || !strings.Contains(body, old.SessionID) || strings.Contains(body, "--session-id") {
		t.Fatalf("launcher:\n%s", body)
	}
	entries, _ := e.reg.List()
	if len(entries) != 1 || entries[0].WindowID != res.Window.ID || entries[0].TTY != res.Window.TTY ||
		entries[0].Status != registry.StatusRunning || !entries[0].Hub || entries[0].SessionID != old.SessionID {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq004StatusTextCleaned(t *testing.T) {
	e := newEnv(t)
	text := "updated\x1b[31m to 1.2\nsecond line" + strings.Repeat("x", 5000)
	if err := os.WriteFile(e.st.StatusFile, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := e.st.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsRune(res.UpdateStatus, 0x1b) || !strings.HasPrefix(res.UpdateStatus, "updated[31m to 1.2\nsecond line") {
		t.Fatalf("status %q", res.UpdateStatus)
	}
	if len(res.UpdateStatus) != maxStatus {
		t.Fatalf("status length %d", len(res.UpdateStatus))
	}
}

func TestReq004StatusMissing(t *testing.T) {
	e := newEnv(t)
	res, err := e.st.Start(context.Background())
	if err != nil || res.UpdateStatus != "" {
		t.Fatalf("result %+v, err %v", res, err)
	}
}

func TestReq004StatusUnreadable(t *testing.T) {
	e := newEnv(t)
	if err := os.Mkdir(e.st.StatusFile, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.Start(context.Background()); err == nil {
		t.Fatal("Start returned no error")
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows open", n)
	}
}

func TestRunsClaude(t *testing.T) {
	cases := map[string]bool{
		"claude --name hub":                   true,
		"/opt/homebrew/bin/claude --resume x": true,
		"node /x/claude-code/cli.js":          true,
		"-zsh":                                false,
		"vim /tmp/claude/notes":               false,
		"":                                    false,
	}
	for cmd, want := range cases {
		if got := runsClaude([]string{cmd}); got != want {
			t.Errorf("runsClaude(%q) = %v, want %v", cmd, got, want)
		}
	}
}

// failOpen opens a window and then fails, as Terminal does when its reply
// cannot be parsed.
type failOpen struct{ *terminal.Fake }

func (f failOpen) Open(ctx context.Context, req terminal.OpenRequest) (terminal.Window, error) {
	if _, err := f.Fake.Open(ctx, req); err != nil {
		return terminal.Window{}, err
	}
	return terminal.Window{}, errors.New("open: unexpected osascript output")
}

func TestReq003FailedOpenClosesTheWindowItOpened(t *testing.T) {
	e := newEnv(t)
	other, err := e.term.Open(context.Background(), terminal.OpenRequest{Name: "web", Dir: e.dir, Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	e.st.Terminal = failOpen{e.term}
	_, err = e.st.Start(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unexpected osascript output") {
		t.Fatalf("error = %v", err)
	}
	ws := e.term.Windows()
	if len(ws) != 1 || ws[0].ID != other.ID {
		t.Fatalf("windows %+v, want only the unrelated one", ws)
	}
}

func TestReq003FailedOpenWithNoListerStillFails(t *testing.T) {
	e := newEnv(t)
	e.st.Terminal = openOnly{failOpen{e.term}}
	if _, err := e.st.Start(context.Background()); err == nil {
		t.Fatal("want the open error")
	}
}

// openOnly hides List, so the starter cannot look for stray windows.
type openOnly struct{ t terminal.Terminal }

func (o openOnly) Open(ctx context.Context, r terminal.OpenRequest) (terminal.Window, error) {
	return o.t.Open(ctx, r)
}
func (o openOnly) Close(ctx context.Context, w terminal.Window) error { return o.t.Close(ctx, w) }
