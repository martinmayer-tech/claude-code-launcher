package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

func TestReq004ResultFileRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "probe")
	path := filepath.Join(dir, "a.json")
	want := ProbeResult{Status: StatusFail, Detail: "denied", Fix: "allow it"}
	if err := WriteResult(path, want); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	dinfo, _ := os.Stat(dir)
	if info.Mode().Perm() != 0o600 || dinfo.Mode().Perm() != 0o700 {
		t.Fatalf("modes %v %v", info.Mode(), dinfo.Mode())
	}
	got, err := ReadResult(path)
	if err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestReq004ReadResultRejectsBadFiles(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"status":    `{"status":"maybe"}`,
		"json":      `not json`,
		"oversized": `{"status":"ok","detail":"` + strings.Repeat("a", 5000) + `"}`,
	}
	for name, body := range cases {
		p := filepath.Join(dir, name+".json")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadResult(p); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if _, err := ReadResult(filepath.Join(dir, "missing.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing: %v", err)
	}
}

func TestReq004RunTerminalProbeWritesOkAndFail(t *testing.T) {
	data := t.TempDir()
	out := filepath.Join(ProbeDir(data), "x.json")
	if err := RunTerminalProbe(context.Background(), &terminal.Fake{Dir: t.TempDir()}, out); err != nil {
		t.Fatal(err)
	}
	if r, _ := ReadResult(out); r.Status != StatusOK {
		t.Fatalf("result %+v", r)
	}
	denied := &terminal.Fake{Dir: t.TempDir(), ListErr: terminal.ErrPermission}
	if err := RunTerminalProbe(context.Background(), denied, out); err != nil {
		t.Fatal(err)
	}
	r, _ := ReadResult(out)
	if r.Status != StatusFail || r.Fix != FixAutomation {
		t.Fatalf("result %+v", r)
	}
	other := &terminal.Fake{Dir: t.TempDir(), ListErr: errors.New("osascript missing")}
	if err := RunTerminalProbe(context.Background(), other, out); err != nil {
		t.Fatal(err)
	}
	if r, _ := ReadResult(out); r.Status != StatusFail || !strings.Contains(r.Detail, "osascript missing") {
		t.Fatalf("result %+v", r)
	}
}

func TestReq004CheckOutAcceptsOnlyAProbeFile(t *testing.T) {
	data := t.TempDir()
	good := filepath.Join(ProbeDir(data), "a1.json")
	if err := CheckOut(data, good); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		"a1.json", "", filepath.Join(data, "a1.json"), filepath.Join(ProbeDir(data), "sub", "a1.json"),
		filepath.Join(ProbeDir(data), "a1.txt"), filepath.Join(ProbeDir(data), "..", "x.json"),
	} {
		if err := CheckOut(data, bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func envFor(t *testing.T, onSleep func(path string)) (Env, string) {
	t.Helper()
	data := t.TempDir()
	path := filepath.Join(ProbeDir(data), "abc123.json")
	sleeps := 0
	return Env{
		DataDir: data, Exe: "/home/x/.local/bin/ccl", Timeout: 30 * time.Second, Interval: 5 * time.Second,
		NewID: func() string { return "abc123" },
		Sleep: func(_ time.Duration) {
			sleeps++
			if onSleep != nil && sleeps == 2 {
				onSleep(path)
			}
		},
	}, path
}

func TestReq004TerminalWindowProbeReportsTheFile(t *testing.T) {
	env, _ := envFor(t, func(p string) { _ = WriteResult(p, ProbeResult{Status: StatusOK, Detail: "listed"}) })
	term := &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")}
	got := (&TerminalWindowProbe{Env: env, Term: term}).Probe(context.Background())
	if got.Status != StatusOK || got.Detail != "listed" {
		t.Fatalf("got %+v", got)
	}
	if len(term.Windows()) != 0 {
		t.Fatal("the window stayed open")
	}
	if _, err := os.Stat(filepath.Join(ProbeDir(env.DataDir), "abc123.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("probe file remains: %v", err)
	}
}

func TestReq004TerminalWindowProbeTimesOut(t *testing.T) {
	env, _ := envFor(t, nil)
	term := &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")}
	got := (&TerminalWindowProbe{Env: env, Term: term}).Probe(context.Background())
	if got.Status != StatusFail || !strings.Contains(got.Detail, "Terminal window") || got.Fix == "" {
		t.Fatalf("got %+v", got)
	}
	if len(term.Windows()) != 0 {
		t.Fatal("the window stayed open")
	}
}

func TestReq004TerminalWindowProbeReportsAnOpenFailure(t *testing.T) {
	env, _ := envFor(t, nil)
	got := (&TerminalWindowProbe{Env: env, Term: failingTerminal{terminal.ErrPermission}}).Probe(context.Background())
	if got.Status != StatusFail || got.Fix != FixAutomation {
		t.Fatalf("got %+v", got)
	}
	got = (&TerminalWindowProbe{Env: env, Term: failingTerminal{errors.New("boom")}}).Probe(context.Background())
	if got.Status != StatusFail || !strings.Contains(got.Detail, "boom") {
		t.Fatalf("got %+v", got)
	}
}

type failingTerminal struct{ err error }

func (f failingTerminal) Open(context.Context, terminal.OpenRequest) (terminal.Window, error) {
	return terminal.Window{}, f.err
}
func (f failingTerminal) Close(context.Context, terminal.Window) error { return f.err }

func TestReq004HubBashProbeRunsClaudeInTheHubFolder(t *testing.T) {
	env, path := envFor(t, nil)
	run := &fakeRunner{fn: func(lifecycle.Cmd) (string, error) {
		_ = WriteResult(path, ProbeResult{Status: StatusOK, Detail: "listed"})
		return "done", nil
	}}
	p := &HubBashProbe{Env: env, Runner: run, HubDir: "/data/hub"}
	got := p.Probe(context.Background())
	if got.Status != StatusOK {
		t.Fatalf("got %+v", got)
	}
	c := run.calls[0]
	if c.Path != "claude" || c.Dir != "/data/hub" || c.Args[0] != "-p" || c.Args[2] != "--allowedTools" {
		t.Fatalf("call %+v", c)
	}
	if c.Args[3] != "Bash(/home/x/.local/bin/ccl probe terminal:*)" {
		t.Fatalf("allowed tools %q", c.Args[3])
	}
	if !strings.Contains(c.Args[1], path) {
		t.Fatalf("prompt %q lacks the path", c.Args[1])
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("probe file remains: %v", err)
	}
}

func TestReq004HubBashProbeFailsWithoutAFile(t *testing.T) {
	env, _ := envFor(t, nil)
	run := &fakeRunner{fn: func(lifecycle.Cmd) (string, error) { return "Not logged in", errors.New("exit 1") }}
	got := (&HubBashProbe{Env: env, Runner: run, HubDir: "/data/hub"}).Probe(context.Background())
	if got.Status != StatusFail || !strings.Contains(got.Detail, "Not logged in") || got.Fix == "" {
		t.Fatalf("got %+v", got)
	}
}

func TestReq004LaunchdProbeLoadsAndUnloadsTheJob(t *testing.T) {
	env, path := envFor(t, nil)
	var plist string
	run := &fakeRunner{}
	run.fn = func(c lifecycle.Cmd) (string, error) {
		if len(c.Args) > 0 && c.Args[0] == "bootstrap" {
			plist = c.Args[2]
			body, err := os.ReadFile(plist)
			if err != nil || !strings.Contains(string(body), "<key>RunAtLoad</key>") || !strings.Contains(string(body), path) {
				t.Errorf("plist %q, %v", body, err)
			}
			_ = WriteResult(path, ProbeResult{Status: StatusOK, Detail: "listed"})
		}
		return "", nil
	}
	p := &LaunchdProbe{Env: env, Runner: run, UID: 501, Home: "/home/x", Path: "/usr/bin"}
	got := p.Probe(context.Background())
	if got.Status != StatusOK {
		t.Fatalf("got %+v", got)
	}
	if len(run.calls) != 2 || run.calls[0].Args[0] != "bootstrap" || run.calls[1].Args[0] != "bootout" {
		t.Fatalf("calls %+v", run.calls)
	}
	if run.calls[1].Args[1] != "gui/501/com.ccl.probe.abc123" {
		t.Fatalf("bootout %q", run.calls[1].Args)
	}
	if _, err := os.Stat(plist); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("plist remains: %v", err)
	}
}

func TestReq004LaunchdProbeReportsFailures(t *testing.T) {
	env, _ := envFor(t, nil)
	run := &fakeRunner{fn: func(c lifecycle.Cmd) (string, error) {
		if c.Args[0] == "bootstrap" {
			return "Bootstrap failed: 5", errors.New("exit 5")
		}
		return "", nil
	}}
	got := (&LaunchdProbe{Env: env, Runner: run, UID: 501, Home: "/h", Path: "/p"}).Probe(context.Background())
	if got.Status != StatusFail || !strings.Contains(got.Detail, "Bootstrap failed") {
		t.Fatalf("got %+v", got)
	}
	env2, _ := envFor(t, nil)
	got = (&LaunchdProbe{Env: env2, Runner: &fakeRunner{}, UID: 501, Home: "/h", Path: "/p"}).Probe(context.Background())
	if got.Status != StatusFail || !strings.Contains(got.Detail, "launchd job") {
		t.Fatalf("timeout %+v", got)
	}
}

func TestReq004ProbeNamesAndDefaults(t *testing.T) {
	names := map[string]Prober{
		"automation-terminal-window": &TerminalWindowProbe{},
		"automation-hub-bash":        &HubBashProbe{},
		"automation-launchd":         &LaunchdProbe{},
	}
	for want, p := range names {
		if p.Name() != want {
			t.Errorf("%T name %q", p, p.Name())
		}
	}
	id := Env{}.newID()
	if len(id) != 16 || id == (Env{}).newID() {
		t.Errorf("random id %q", id)
	}
	if (Env{}).timeout() != 30*time.Second || (Env{}).interval() != time.Second {
		t.Error("default timing")
	}
}

func TestStep32Req004FixNamesTheFailure(t *testing.T) {
	timeout := fixFor(fmt.Errorf("list.applescript: %w", terminal.ErrTimeout))
	if !strings.Contains(timeout, "timed out") || !strings.Contains(timeout, "Automation") {
		t.Fatalf("timeout fix %q", timeout)
	}
	parse := fixFor(errors.New(`open: unexpected osascript output "999tab/dev/ttys001"`))
	if !strings.Contains(parse, "output") || strings.Contains(parse, "by hand") {
		t.Fatalf("parse fix %q", parse)
	}
	other := fixFor(errors.New("boom"))
	if strings.Contains(other, "by hand") || other == "" {
		t.Fatalf("other fix %q", other)
	}
	if fixFor(terminal.ErrPermission) != FixAutomation {
		t.Fatal("a denied grant lost its fix")
	}
}
