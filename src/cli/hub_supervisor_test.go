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
)

// swapSupervisor points hub ensure at the fakes of e. A nil lock means no lock holder.
func swapSupervisor(t *testing.T, e *hubEnv, jobOpen bool, lockErr error) {
	t.Helper()
	saved := newHubSupervisor
	newHubSupervisor = func() (*hub.Supervisor, error) {
		st, err := newHubStarter()
		if err != nil {
			return nil, err
		}
		return &hub.Supervisor{
			Hub: st, Dir: filepath.Join(e.root, "ccl"),
			Lock:    func() (func(), error) { return func() {}, lockErr },
			JobOpen: func() (bool, error) { return jobOpen, nil },
		}, nil
	}
	t.Cleanup(func() { newHubSupervisor = saved })
}

func TestReq001HubEnsureStartsAMissingHub(t *testing.T) {
	e := newHubEnv(t)
	swapSupervisor(t, e, false, nil)
	out, errOut, code := run("hub", "ensure", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Action    string
		Reason    string
		SessionID string
		WindowID  string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	if got.Action != "started" || got.SessionID == "" || got.WindowID == "" {
		t.Fatalf("got %+v", got)
	}
	if n := len(e.term.Windows()); n != 1 {
		t.Fatalf("%d windows, want 1", n)
	}
}

func TestReq001HubEnsureText(t *testing.T) {
	e := newHubEnv(t)
	swapSupervisor(t, e, false, nil)
	out, _, code := run("hub", "ensure")
	if code != 0 || !strings.Contains(out, "Started the hub") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq001HubEnsureRunningText(t *testing.T) {
	e := newHubEnv(t)
	swapSupervisor(t, e, false, nil)
	savedStarter := newHubStarter
	t.Cleanup(func() { newHubStarter = savedStarter })
	newHubStarter = func() (*hub.Starter, error) {
		s, err := savedStarter()
		if s != nil {
			s.Procs = claudeProcs{}
		}
		return s, err
	}
	if _, _, code := run("hub", "start"); code != 0 {
		t.Fatalf("start code %d", code)
	}
	out, _, code := run("hub", "ensure")
	if code != 0 || !strings.Contains(out, "The hub runs") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq001HubEnsureFourthFailureStopsTheSupervisor(t *testing.T) {
	e := newHubEnv(t)
	swapSupervisor(t, e, false, nil)
	for i := 0; i < 3; i++ {
		if _, errOut, code := run("hub", "ensure"); code != 0 {
			t.Fatalf("start %d: code %d, stderr %q", i+1, code, errOut)
		}
	}
	out, errOut, code := run("hub", "ensure")
	if code != 0 || !strings.Contains(out, "stopped") || !strings.Contains(out, "ccl hub start") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
	if n := len(e.term.Windows()); n != 3 {
		t.Fatalf("%d windows, want 3", n)
	}
	b, err := os.ReadFile(filepath.Join(e.root, "ccl", "hub-health.json"))
	if err != nil || !strings.Contains(string(b), `"state": "stopped"`) {
		t.Fatalf("health file %q, err %v", b, err)
	}
}

func TestReq003HubEnsureSkips(t *testing.T) {
	for name, tc := range map[string]struct {
		jobOpen bool
		lockErr error
		reason  string
	}{
		"lock held": {lockErr: lifecycle.ErrLocked, reason: "update job running"},
		"open job":  {jobOpen: true, reason: "a job is open"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newHubEnv(t)
			swapSupervisor(t, e, tc.jobOpen, tc.lockErr)
			out, errOut, code := run("hub", "ensure")
			if code != 0 || errOut != "" || !strings.Contains(out, tc.reason) {
				t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
			}
			if n := len(e.term.Windows()); n != 0 {
				t.Fatalf("%d windows, want 0", n)
			}
		})
	}
}

func TestReq001HubEnsureWiringErrorExitsOne(t *testing.T) {
	saved := newHubSupervisor
	t.Cleanup(func() { newHubSupervisor = saved })
	newHubSupervisor = func() (*hub.Supervisor, error) { return nil, errors.New("no home folder") }
	_, errOut, code := run("hub", "ensure")
	if code != 1 || !strings.Contains(errOut, "no home folder") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

type recordRunner struct{ calls []string }

func (r *recordRunner) Run(_ context.Context, c lifecycle.Cmd) (string, error) {
	r.calls = append(r.calls, strings.Join(c.Args, " "))
	return "", nil
}

func swapAgent(t *testing.T) (*hub.Agent, *recordRunner) {
	t.Helper()
	root := t.TempDir()
	rr := &recordRunner{}
	a := &hub.Agent{
		Dir: filepath.Join(root, "LaunchAgents"), Exe: "/usr/local/bin/ccl",
		LogFile: filepath.Join(root, "logs", "hub-supervisor.log"), UID: 501,
		Home: "/Users/tester", Path: "/usr/bin", Runner: rr,
	}
	saved := newHubAgent
	newHubAgent = func() (*hub.Agent, error) { return a, nil }
	t.Cleanup(func() { newHubAgent = saved })
	return a, rr
}

func TestReq004HubAgentInstallAndRemove(t *testing.T) {
	a, rr := swapAgent(t)
	out, errOut, code := run("hub", "agent", "install", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("install: code %d, stderr %q", code, errOut)
	}
	var got struct {
		Plist string
		Done  string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Plist != a.PlistPath() || got.Done != "installed" {
		t.Fatalf("install stdout %q, got %+v, err %v", out, got, err)
	}
	if _, err := os.Stat(a.PlistPath()); err != nil {
		t.Fatalf("plist missing: %v", err)
	}
	out, _, code = run("hub", "agent", "remove")
	if code != 0 || !strings.Contains(out, "Removed") {
		t.Fatalf("remove: code %d, stdout %q", code, out)
	}
	if _, err := os.Stat(a.PlistPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("plist left behind: %v", err)
	}
	if len(rr.calls) != 3 {
		t.Fatalf("launchctl calls %q, want 3", rr.calls)
	}
}

func TestReq004HubAgentInstallText(t *testing.T) {
	swapAgent(t)
	out, _, code := run("hub", "agent", "install")
	if code != 0 || !strings.Contains(out, "Installed") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}

func TestReq004HubAgentWiringErrorExitsOne(t *testing.T) {
	saved := newHubAgent
	t.Cleanup(func() { newHubAgent = saved })
	newHubAgent = func() (*hub.Agent, error) { return nil, errors.New("no home folder") }
	for _, sub := range []string{"install", "remove"} {
		if _, errOut, code := run("hub", "agent", sub); code != 1 || !strings.Contains(errOut, "no home folder") {
			t.Fatalf("%s: code %d, stderr %q", sub, code, errOut)
		}
	}
}

func TestReq001HubSupervisorUsage(t *testing.T) {
	newHubEnv(t)
	for _, args := range [][]string{
		{"hub", "ensure", "extra"},
		{"hub", "agent"},
		{"hub", "agent", "start"},
		{"hub", "agent", "install", "extra"},
		{"hub", "agent", "remove", "extra"},
	} {
		_, errOut, code := run(args...)
		if code != 2 || !strings.Contains(errOut, "usage: ccl hub start") || !strings.Contains(errOut, "agent install") {
			t.Errorf("%v: code %d, stderr %q", args, code, errOut)
		}
	}
}
