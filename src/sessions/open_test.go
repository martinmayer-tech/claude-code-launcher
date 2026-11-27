package sessions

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

type env struct {
	root string
	reg  *registry.Registry
	term *terminal.Fake
	op   *Opener
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{
		root: t.TempDir(),
		reg:  registry.Open(t.TempDir()),
		term: &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
	}
	e.op = &Opener{Terminal: e.term, Registry: e.reg, NewID: func() string { return "11111111-2222-4333-8444-555555555555" }}
	return e
}

func (e *env) repo(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(e.root, name)
	if err := os.MkdirAll(filepath.Join(p, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReq001ArgvInLauncher(t *testing.T) {
	e := newEnv(t)
	repo := e.repo(t, "catalogue")
	res, err := e.op.Open(context.Background(), Request{Repo: repo, RemoteControl: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Name != "catalogue" || res.SessionID != "11111111-2222-4333-8444-555555555555" || res.Window.ID == "" || !res.AwaitsTrust {
		t.Fatalf("result %+v", res)
	}
	body, err := os.ReadFile(res.Window.Launcher)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"claude", "--session-id", res.SessionID, "--name", "--remote-control", "catalogue"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("launcher lacks %q:\n%s", want, body)
		}
	}
}

func TestReq001NoGitFolder(t *testing.T) {
	e := newEnv(t)
	plain := filepath.Join(e.root, "plain")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{plain, filepath.Join(e.root, "missing")} {
		if _, err := e.op.Open(context.Background(), Request{Repo: p}); !errors.Is(err, ErrNotGitRepo) {
			t.Fatalf("%s: err %v", p, err)
		}
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows opened", n)
	}
}

func TestReq001GitFile(t *testing.T) {
	e := newEnv(t)
	wt := filepath.Join(e.root, "wt")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.op.Open(context.Background(), Request{Repo: wt}); err != nil {
		t.Fatal(err)
	}
}

func TestReq002SuffixAndExplicitName(t *testing.T) {
	e := newEnv(t)
	repo := e.repo(t, "app")
	var names []string
	for range 3 {
		res, err := e.op.Open(context.Background(), Request{Repo: repo})
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, res.Name)
	}
	if got := strings.Join(names, ","); got != "app,app-2,app-3" {
		t.Fatalf("names %s", got)
	}
	_, err := e.op.Open(context.Background(), Request{Repo: repo, Name: "app-2"})
	if !errors.Is(err, ErrNameInUse) {
		t.Fatalf("err %v", err)
	}
	if n := len(e.term.Windows()); n != 3 {
		t.Fatalf("%d windows", n)
	}
}

func TestReq002InvalidName(t *testing.T) {
	e := newEnv(t)
	repo := e.repo(t, "app")
	long := strings.Repeat("a", 65)
	for _, name := range []string{"a/b", "a b", "..", "a:b", long} {
		if _, err := e.op.Open(context.Background(), Request{Repo: repo, Name: name}); !errors.Is(err, ErrInvalidName) {
			t.Errorf("name %q: err %v", name, err)
		}
	}
	bad := e.repo(t, "my repo")
	if _, err := e.op.Open(context.Background(), Request{Repo: bad}); !errors.Is(err, ErrInvalidName) {
		t.Errorf("folder name: err %v", err)
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows", n)
	}
}

func TestReq003RunningEntry(t *testing.T) {
	e := newEnv(t)
	repo := e.repo(t, "app")
	res, err := e.op.Open(context.Background(), Request{Repo: repo})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := e.reg.List()
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries %v, err %v", entries, err)
	}
	got := entries[0]
	if got.Status != registry.StatusRunning || got.RepoPath != repo || got.SessionID != res.SessionID || got.WindowID != res.Window.ID || got.TTY != res.Window.TTY || got.Hub {
		t.Fatalf("entry %+v", got)
	}
}

func TestReq003FailedWriteClosesWindow(t *testing.T) {
	e := newEnv(t)
	repo := e.repo(t, "app")
	// A file where the registry folder should be makes every write fail.
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	e.op.Registry = registry.Open(filepath.Join(blocker, "sub"))
	if _, err := e.op.Open(context.Background(), Request{Repo: repo}); err == nil {
		t.Fatal("want an error")
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows left", n)
	}
}

// raceRegistry adds the default name to the registry once, just before the
// opener's own write, to model a second ccl open.
func TestReq002RaceRetries(t *testing.T) {
	e := newEnv(t)
	repo := e.repo(t, "app")
	e.op.beforeAdd = func() {
		e.op.beforeAdd = nil
		_ = e.reg.Add(registry.Entry{Name: "app", Status: registry.StatusRunning})
	}
	res, err := e.op.Open(context.Background(), Request{Repo: repo})
	if err != nil || res.Name != "app-2" {
		t.Fatalf("res %+v, err %v", res, err)
	}
	if n := len(e.term.Windows()); n != 1 {
		t.Fatalf("%d windows", n)
	}
}

func TestReq002RaceExplicitName(t *testing.T) {
	e := newEnv(t)
	repo := e.repo(t, "app")
	e.op.beforeAdd = func() {
		e.op.beforeAdd = nil
		_ = e.reg.Add(registry.Entry{Name: "work", Status: registry.StatusRunning})
	}
	_, err := e.op.Open(context.Background(), Request{Repo: repo, Name: "work"})
	if !errors.Is(err, ErrNameInUse) {
		t.Fatalf("err %v", err)
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows", n)
	}
}

func TestReq003OffPassesNoRemoteControl(t *testing.T) {
	e := newEnv(t)
	res, err := e.op.Open(context.Background(), Request{Repo: e.repo(t, "app")})
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(res.Window.Launcher)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "--remote-control") {
		t.Fatalf("launcher holds the flag:\n%s", body)
	}
	for _, want := range []string{"--session-id", "--name"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("launcher lacks %q:\n%s", want, body)
		}
	}
	entries, _ := e.reg.List()
	if len(entries) != 1 || entries[0].RemoteControl {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq003OnRecordsRemoteControl(t *testing.T) {
	e := newEnv(t)
	if _, err := e.op.Open(context.Background(), Request{Repo: e.repo(t, "app"), RemoteControl: true}); err != nil {
		t.Fatal(err)
	}
	entries, _ := e.reg.List()
	if len(entries) != 1 || !entries[0].RemoteControl {
		t.Fatalf("entries %+v", entries)
	}
}
