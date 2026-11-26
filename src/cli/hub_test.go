package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/hub"
	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

type noProcs struct{}

func (noProcs) OnTTY(string) ([]string, error) { return nil, nil }

type hubEnv struct {
	root string
	dir  string
	reg  *registry.Registry
	term *terminal.Fake
}

// newHubEnv points the hub command at fakes and temporary folders.
func newHubEnv(t *testing.T) *hubEnv {
	t.Helper()
	root := t.TempDir()
	e := &hubEnv{
		root: root,
		dir:  filepath.Join(root, "hub"),
		reg:  registry.Open(filepath.Join(root, "reg")),
		term: &terminal.Fake{Dir: filepath.Join(root, "launchers")},
	}
	saved := newHubStarter
	newHubStarter = func() (*hub.Starter, error) {
		return &hub.Starter{
			Terminal: e.term, Registry: e.reg, Procs: noProcs{}, Dir: e.dir,
			StatusFile: filepath.Join(root, "update.json"),
		}, nil
	}
	t.Cleanup(func() { newHubStarter = saved })
	return e
}

func TestReq002HubStartJSON(t *testing.T) {
	e := newHubEnv(t)
	out, errOut, code := run("hub", "start", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Name           string
		SessionID      string
		WindowID       string
		Resumed        bool
		AlreadyRunning bool
		UpdateStatus   string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	if got.Name != "hub" || got.SessionID == "" || got.WindowID == "" || got.Resumed || got.AlreadyRunning {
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
	for _, want := range []string{"--remote-control", "Launcher", "--session-id"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("launcher lacks %q", want)
		}
	}
	entries, err := e.reg.List()
	if err != nil || len(entries) != 1 || !entries[0].Hub {
		t.Fatalf("entries %+v, err %v", entries, err)
	}
}

func TestReq002HubStartText(t *testing.T) {
	e := newHubEnv(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(e.dir), "update.json"), []byte("updated to 1.2"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, code := run("hub", "start")
	if code != 0 || !strings.Contains(out, "Started the hub") || !strings.Contains(out, "Update status: updated to 1.2") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq003HubStartAlreadyRunning(t *testing.T) {
	e := newHubEnv(t)
	if err := e.reg.Add(registry.Entry{Name: "hub", Hub: true, SessionID: "s", WindowID: "7", TTY: "/dev/ttys007"}); err != nil {
		t.Fatal(err)
	}
	saved := newHubStarter
	t.Cleanup(func() { newHubStarter = saved })
	newHubStarter = func() (*hub.Starter, error) {
		s, _ := saved()
		s.Procs = claudeProcs{}
		return s, nil
	}
	out, _, code := run("hub", "start")
	if code != 0 || !strings.Contains(out, "already runs") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	if n := len(e.term.Windows()); n != 0 {
		t.Fatalf("%d windows", n)
	}
}

type claudeProcs struct{}

func (claudeProcs) OnTTY(string) ([]string, error) { return []string{"claude --name hub"}, nil }

func TestReq002HubResumedText(t *testing.T) {
	e := newHubEnv(t)
	if err := e.reg.Add(registry.Entry{Name: "hub", Hub: true, SessionID: "s", WindowID: "7", TTY: "/dev/ttys007"}); err != nil {
		t.Fatal(err)
	}
	out, _, code := run("hub", "start")
	if code != 0 || !strings.Contains(out, "Resumed the hub") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq002HubUsage(t *testing.T) {
	newHubEnv(t)
	for _, args := range [][]string{{"hub"}, {"hub", "stop"}, {"hub", "start", "extra"}, {"hub", "start", "--x"}} {
		_, errOut, code := run(args...)
		if code != 2 || !strings.Contains(errOut, "usage: ccl hub start") {
			t.Errorf("%v: code %d, stderr %q", args, code, errOut)
		}
	}
}

func TestReq002HubNameClash(t *testing.T) {
	e := newHubEnv(t)
	if err := e.reg.Add(registry.Entry{Name: "hub", SessionID: "s"}); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := run("hub", "start")
	if code != 1 || !strings.Contains(errOut, "not the hub") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

// homeEnv points the real hub wiring at a temporary home, with fake windows.
func homeEnv(t *testing.T) (*terminal.Fake, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir, err := registry.DefaultDir()
	if err != nil {
		t.Fatal(err)
	}
	term := &terminal.Fake{Dir: filepath.Join(home, "launchers")}
	saved := newHubStarter
	newHubStarter = func() (*hub.Starter, error) {
		s, err := defaultHubStarter()
		if err != nil {
			return nil, err
		}
		s.Terminal, s.Procs = term, noProcs{}
		return s, nil
	}
	t.Cleanup(func() { newHubStarter = saved })
	return term, dir
}

func TestReq001HubStarterUsesTheLifecycleStatusPath(t *testing.T) {
	_, dir := homeEnv(t)
	s, err := defaultHubStarter()
	if err != nil {
		t.Fatal(err)
	}
	if want := lifecycle.StatusPath(dir); s.StatusFile != want {
		t.Fatalf("StatusFile = %q, want %q", s.StatusFile, want)
	}
}

func TestReq002HubStartShowsTheStatusThatLifecycleWrote(t *testing.T) {
	_, dir := homeEnv(t)
	st := lifecycle.Status{
		SchemaVersion: lifecycle.SchemaVersion, ID: "0123456789abcdef", Kind: lifecycle.KindUpdate,
		State: lifecycle.StatusDone, Outcome: lifecycle.OutcomeUpgraded, VersionAfter: "9.8.7",
	}
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lifecycle.StatusPath(dir), b, 0o600); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := run("hub", "start")
	if code != 0 || !strings.Contains(out, "Update status: ") || !strings.Contains(out, "9.8.7") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestReq002HubStartWithNoStatusFileShowsNoStatus(t *testing.T) {
	homeEnv(t)
	out, errOut, code := run("hub", "start")
	if code != 0 || strings.Contains(out, "Update status:") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func writeStoppedHealth(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "hub-health.json")
	body := `{"schemaVersion":1,"state":"stopped","detail":"x","updatedAt":"2026-11-26T07:00:00Z","starts":["2026-11-26T07:00:00Z"]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func stoppedSupervisor(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := writeStoppedHealth(t, dir)
	saved := newHubSupervisor
	newHubSupervisor = func() (*hub.Supervisor, error) {
		return &hub.Supervisor{
			Hub: stoppedHub{}, Dir: dir,
			Lock:    func() (func(), error) { return func() {}, nil },
			JobOpen: func() (bool, error) { return false, nil },
		}, nil
	}
	t.Cleanup(func() { newHubSupervisor = saved })
	return path
}

type stoppedHub struct{}

func (stoppedHub) Running() (bool, error) { return false, nil }
func (stoppedHub) Start(context.Context) (hub.Result, error) {
	return hub.Result{}, errors.New("a stopped supervisor must not start the hub")
}

func TestReq004HubEnsureNamesTheStoppedStateAndTheFix(t *testing.T) {
	stoppedSupervisor(t)
	out, errOut, code := run("hub", "ensure")
	if code != 0 || !strings.Contains(out, "stopped") || !strings.Contains(out, "ccl hub start") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestReq004HubEnsureJSONNamesTheStoppedAction(t *testing.T) {
	stoppedSupervisor(t)
	out, _, code := run("hub", "ensure", "--json")
	var got struct{ Action string }
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || got.Action != "stopped" {
		t.Fatalf("code %d, stdout %q, err %v", code, out, err)
	}
}

func TestReq002HubStartClearsTheStoppedState(t *testing.T) {
	e := newHubEnv(t)
	path := writeStoppedHealth(t, e.root)
	saved := newHubStarter
	newHubStarter = func() (*hub.Starter, error) {
		st, err := saved()
		if st != nil {
			st.HealthDir = e.root
		}
		return st, err
	}
	t.Cleanup(func() { newHubStarter = saved })
	if _, errOut, code := run("hub", "start"); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), `"state": "ok"`) {
		t.Fatalf("health %q, err %v", b, err)
	}
}
