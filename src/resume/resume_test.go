package resume

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// harness is a fake clock, a recording terminal, and a process table in one.
// Each window's claude lives for lifetimes[n] ticks after it opens, where n is
// the zero-based count of windows opened. A lifetime of -1 means forever.
type harness struct {
	t         *testing.T
	ticks     int
	lifetimes []int
	opened    []terminal.OpenRequest
	openedAt  map[string]int
	lifeOf    map[string]int
	closed    []string
	all       []string
	allErr    error
	ttyErr    error
	extra     map[string][]string // fixed commands by tty
	openErr   error
}

func newHarness(t *testing.T, lifetimes ...int) *harness {
	return &harness{t: t, lifetimes: lifetimes, openedAt: map[string]int{}, lifeOf: map[string]int{}, extra: map[string][]string{}}
}

func (h *harness) Open(_ context.Context, req terminal.OpenRequest) (terminal.Window, error) {
	if h.openErr != nil {
		return terminal.Window{}, h.openErr
	}
	n := len(h.opened)
	h.opened = append(h.opened, req)
	w := terminal.Window{ID: fmt.Sprint(n + 1), TTY: fmt.Sprintf("/dev/ttys%03d", n+1), Title: "ccl:" + req.Name + ":u"}
	h.openedAt[w.TTY] = h.ticks
	life := -1
	if n < len(h.lifetimes) {
		life = h.lifetimes[n]
	}
	h.lifeOf[w.TTY] = life
	return w, nil
}

func (h *harness) Close(_ context.Context, w terminal.Window) error {
	h.closed = append(h.closed, w.ID)
	return nil
}

func (h *harness) All() ([]string, error) { return h.all, h.allErr }

func (h *harness) OnTTY(tty string) ([]string, error) {
	if h.ttyErr != nil {
		return nil, h.ttyErr
	}
	if cmds, ok := h.extra[tty]; ok {
		return cmds, nil
	}
	at, ok := h.openedAt[tty]
	if !ok {
		return nil, nil
	}
	life := h.lifeOf[tty]
	if life < 0 || h.ticks-at < life {
		return []string{"-zsh", "claude --resume x"}, nil
	}
	return []string{"-zsh"}, nil
}

func (h *harness) sleep(d time.Duration) { h.ticks += int(d / time.Second) }

func (h *harness) resumer(t *testing.T) (*Resumer, *registry.Registry) {
	reg := registry.Open(t.TempDir())
	return &Resumer{Terminal: h, Registry: reg, Procs: h, Sleep: h.sleep}, reg
}

var session = Session{ID: "abc-123", Title: "T", CWD: "/work/api"}

func TestReq003LauncherArgv(t *testing.T) {
	h := newHarness(t)
	r, _ := h.resumer(t)
	res, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session, RemoteControl: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.opened) != 1 {
		t.Fatalf("opened %d windows", len(h.opened))
	}
	req := h.opened[0]
	want := []string{"--resume", "abc-123", "--name", "api", "--remote-control", "api"}
	if req.Command != "claude" || !slices.Equal(req.Args, want) || req.Dir != "/work/api" || req.Name != "api" {
		t.Fatalf("request %+v", req)
	}
	if res.Name != "api" || res.SessionID != "abc-123" || res.Fallback {
		t.Fatalf("result %+v", res)
	}
}

func TestReq003NameOverride(t *testing.T) {
	h := newHarness(t)
	r, _ := h.resumer(t)
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session, Name: "my name", RemoteControl: true}); err != nil {
		t.Fatal(err)
	}
	if got := h.opened[0].Args; got[3] != "my name" || got[5] != "my name" {
		t.Fatalf("args %v", got)
	}
}

func TestReq003WritesRegistryEntry(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err != nil {
		t.Fatal(err)
	}
	entries, err := reg.List()
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries %v, err %v", entries, err)
	}
	e := entries[0]
	if e.Name != "api" || e.SessionID != "abc-123" || e.WindowID != "1" || e.TTY != "/dev/ttys001" || e.Status != registry.StatusRunning || e.RepoPath != "/work/api" {
		t.Fatalf("entry %+v", e)
	}
}

func TestReq003FindSession(t *testing.T) {
	sessions := []Session{{ID: "abc-123"}, {ID: "abc-456"}, {ID: "xyz-1"}, {ID: "xyz"}}
	got, err := FindSession(sessions, "xyz-")
	if err != nil || got.ID != "xyz-1" {
		t.Fatalf("prefix: %v %v", got, err)
	}
	got, err = FindSession(sessions, "xyz")
	if err != nil || got.ID != "xyz" {
		t.Fatalf("an exact id beats a longer match: %v %v", got, err)
	}
	_, err = FindSession(sessions, "abc")
	if !errors.Is(err, ErrAmbiguous) || !strings.Contains(err.Error(), "abc-123") || !strings.Contains(err.Error(), "abc-456") {
		t.Fatalf("ambiguous: %v", err)
	}
	if _, err = FindSession(sessions, "nope"); !errors.Is(err, ErrNoSession) {
		t.Fatalf("missing: %v", err)
	}
	for _, bad := range []string{"", "a b", "a;b", "$(x)", strings.Repeat("a", 65)} {
		if _, err = FindSession(sessions, bad); !errors.Is(err, ErrInvalidID) {
			t.Fatalf("%q: %v", bad, err)
		}
	}
}

func TestReq003NameInUse(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	if err := reg.Add(registry.Entry{Name: "api", SessionID: "other-1", TTY: "/dev/ttys099"}); err != nil {
		t.Fatal(err)
	}
	h.extra["/dev/ttys099"] = []string{"claude --resume other-1"}
	_, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if !errors.Is(err, ErrNameInUse) || len(h.opened) != 0 {
		t.Fatalf("err %v, opened %d", err, len(h.opened))
	}
}

func TestReq003OpenErrorPropagates(t *testing.T) {
	h := newHarness(t)
	h.openErr = terminal.ErrPermission
	r, _ := h.resumer(t)
	_, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if !errors.Is(err, terminal.ErrPermission) {
		t.Fatalf("err %v", err)
	}
}

func TestReq004OpenByProcess(t *testing.T) {
	h := newHarness(t)
	h.all = []string{"/usr/bin/vim notes", "claude --resume abc-123 --name x", "ccl resume /work/claude-code-launcher abc-123"}
	r, _ := h.resumer(t)
	_, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if !errors.Is(err, ErrSessionOpen) || len(h.opened) != 0 {
		t.Fatalf("err %v, opened %d", err, len(h.opened))
	}
}

func TestReq004ProcessMatching(t *testing.T) {
	cases := map[string]bool{
		"claude --resume abc-123":                                         true,
		"/opt/homebrew/bin/claude --resume=abc-123":                       true,
		"claude -r abc-123":                                               true,
		"node /usr/lib/@anthropic-ai/claude-code/cli.js --resume abc-123": true,
		"claude --session-id abc-123":                                     true,
		"claude --resume abc-1234":                                        false,
		"claude --resume other":                                           false,
		"ccl resume /work/claude-code-launcher abc-123":                   false,
		"vim abc-123":                                                     false,
		"":                                                                false,
	}
	for line, want := range cases {
		if got := mentionsSession(strings.Fields(line), "abc-123"); got != want {
			t.Errorf("%q: got %v, want %v", line, got, want)
		}
	}
}

func TestReq004OpenByRegistryTTY(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	if err := reg.Add(registry.Entry{Name: "web", SessionID: "abc-123", TTY: "/dev/ttys042"}); err != nil {
		t.Fatal(err)
	}
	h.extra["/dev/ttys042"] = []string{"-zsh", "claude"}
	_, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if !errors.Is(err, ErrSessionOpen) || !strings.Contains(err.Error(), "web") {
		t.Fatalf("err %v", err)
	}
}

func TestReq004ClosedSessionResumes(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	if err := reg.Add(registry.Entry{Name: "api", SessionID: "abc-123", TTY: "/dev/ttys042", Status: registry.StatusExited}); err != nil {
		t.Fatal(err)
	}
	h.extra["/dev/ttys042"] = []string{"-zsh"}
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err != nil {
		t.Fatal(err)
	}
	entries, _ := reg.List()
	if len(entries) != 1 || entries[0].WindowID != "1" || entries[0].Status != registry.StatusRunning {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq004CheckFailuresStopTheResume(t *testing.T) {
	h := newHarness(t)
	h.allErr = errors.New("ps failed")
	r, _ := h.resumer(t)
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err == nil || len(h.opened) != 0 {
		t.Fatalf("err %v, opened %d", err, len(h.opened))
	}
	h = newHarness(t)
	r, reg := h.resumer(t)
	if err := reg.Add(registry.Entry{Name: "web", SessionID: "abc-123", TTY: "/dev/ttys042"}); err != nil {
		t.Fatal(err)
	}
	h.ttyErr = errors.New("ps tty failed")
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err == nil || len(h.opened) != 0 {
		t.Fatalf("err %v, opened %d", err, len(h.opened))
	}
}

func TestReq005EarlyExitThenFallback(t *testing.T) {
	h := newHarness(t, 3, -1)
	r, reg := h.resumer(t)
	res, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session, RemoteControl: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.opened) != 2 || !res.Fallback {
		t.Fatalf("opened %d, result %+v", len(h.opened), res)
	}
	want := []string{"--resume", "abc-123", "--name", "api", "--remote-control", "api", "--settings", `{"remoteControlAtStartup":true}`}
	if !slices.Equal(h.opened[1].Args, want) {
		t.Fatalf("fallback args %v", h.opened[1].Args)
	}
	if !slices.Equal(h.closed, []string{"1"}) {
		t.Fatalf("closed %v", h.closed)
	}
	entries, _ := reg.List()
	if len(entries) != 1 || entries[0].WindowID != "2" {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq005TwoEarlyExitsFail(t *testing.T) {
	h := newHarness(t, 3, 4)
	r, reg := h.resumer(t)
	_, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if !errors.Is(err, ErrResumeFailed) {
		t.Fatalf("err %v", err)
	}
	if !slices.Equal(h.closed, []string{"1", "2"}) {
		t.Fatalf("closed %v", h.closed)
	}
	if entries, _ := reg.List(); len(entries) != 0 {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq005HealthyFirstAttemptOpensOneWindow(t *testing.T) {
	h := newHarness(t, -1)
	r, _ := h.resumer(t)
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err != nil {
		t.Fatal(err)
	}
	if len(h.opened) != 1 || h.ticks != 10 {
		t.Fatalf("opened %d windows after %d ticks", len(h.opened), h.ticks)
	}
}

func TestReq005ClaudeNeverStartsFails(t *testing.T) {
	h := newHarness(t, 0, 0)
	r, _ := h.resumer(t)
	_, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if !errors.Is(err, ErrResumeFailed) {
		t.Fatalf("err %v", err)
	}
	if h.ticks != 20 {
		t.Fatalf("waited %d ticks, want 20", h.ticks)
	}
}

func TestReq005WatchErrorAndCancel(t *testing.T) {
	h := newHarness(t)
	h.ttyErr = errors.New("ps failed")
	r, reg := h.resumer(t)
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err == nil || len(h.closed) != 1 {
		t.Fatalf("err %v, closed %v", err, h.closed)
	}
	if entries, _ := reg.List(); len(entries) != 0 {
		t.Fatalf("entries %+v", entries)
	}
	h = newHarness(t)
	r, _ = h.resumer(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := r.Resume(ctx, Request{Repo: "/work/api", Session: session}); !errors.Is(err, context.Canceled) || len(h.closed) != 1 {
		t.Fatalf("err %v, closed %v", err, h.closed)
	}
}

func TestReq005RegistryFailureClosesWindow(t *testing.T) {
	h := newHarness(t)
	dir := t.TempDir()
	r := &Resumer{Terminal: h, Registry: registry.Open(dir), Procs: h}
	// Put a folder where sessions.json belongs while the watch runs, so Add fails.
	r.Sleep = func(d time.Duration) {
		h.sleep(d)
		_ = os.Mkdir(filepath.Join(dir, "sessions.json"), 0o700)
	}
	_, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if err == nil || len(h.closed) != 1 {
		t.Fatalf("err %v, closed %v", err, h.closed)
	}
}

func TestReq003DefaultSleepIsUsed(t *testing.T) {
	r := &Resumer{}
	if r.sleep() == nil {
		t.Fatal("no default sleep")
	}
}

func TestReq004PsProcesses(t *testing.T) {
	var got [][]string
	p := psProcesses{run: func(name string, args ...string) ([]byte, error) {
		got = append(got, append([]string{name}, args...))
		return []byte("  claude --resume a  \n\n-zsh\n"), nil
	}}
	all, err := p.All()
	if err != nil || len(all) != 2 || all[0] != "claude --resume a" {
		t.Fatalf("All: %v %v", all, err)
	}
	cmds, err := p.OnTTY("/dev/ttys003")
	if err != nil || len(cmds) != 2 {
		t.Fatalf("OnTTY: %v %v", cmds, err)
	}
	if !slices.Equal(got[1], []string{"ps", "-t", "ttys003", "-o", "command="}) {
		t.Fatalf("ps args %v", got[1])
	}
	for _, bad := range []string{"", "/dev/", "-a"} {
		if _, err := p.OnTTY(bad); err == nil {
			t.Fatalf("%q: want an error", bad)
		}
	}
}

func TestReq004PsFailures(t *testing.T) {
	boom := errors.New("boom")
	p := psProcesses{run: func(string, ...string) ([]byte, error) { return nil, boom }}
	if _, err := p.All(); !errors.Is(err, boom) {
		t.Fatalf("All: %v", err)
	}
	if _, err := p.OnTTY("/dev/ttys001"); !errors.Is(err, boom) {
		t.Fatalf("OnTTY: %v", err)
	}
	exit := psProcesses{run: func(string, ...string) ([]byte, error) {
		return nil, exec.Command("false").Run()
	}}
	cmds, err := exit.OnTTY("/dev/ttys001")
	if err != nil || len(cmds) != 0 {
		t.Fatalf("exit status 1 means no process: %v %v", cmds, err)
	}
	if NewProcesses() == nil {
		t.Fatal("NewProcesses returned nil")
	}
}

func TestReq003OffPassesNoRemoteControl(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err != nil {
		t.Fatal(err)
	}
	want := []string{"--resume", "abc-123", "--name", "api"}
	if !slices.Equal(h.opened[0].Args, want) {
		t.Fatalf("args %v", h.opened[0].Args)
	}
	entries, _ := reg.List()
	if len(entries) != 1 || entries[0].RemoteControl {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq003OnRecordsRemoteControl(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session, RemoteControl: true}); err != nil {
		t.Fatal(err)
	}
	entries, _ := reg.List()
	if len(entries) != 1 || !entries[0].RemoteControl {
		t.Fatalf("entries %+v", entries)
	}
}

func TestReq003OffNeverUsesTheSettingsFallback(t *testing.T) {
	h := newHarness(t, 3, -1)
	r, _ := h.resumer(t)
	res, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session})
	if err != nil {
		t.Fatal(err)
	}
	if res.Fallback {
		t.Fatalf("result %+v", res)
	}
	for _, o := range h.opened {
		if slices.Contains(o.Args, "--settings") || slices.Contains(o.Args, "--remote-control") {
			t.Fatalf("args %v", o.Args)
		}
	}
}
