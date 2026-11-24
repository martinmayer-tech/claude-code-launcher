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
	"github.com/martinmayer-tech/claude-code-launcher/src/install"
	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

type noopRunner struct{ calls []lifecycle.Cmd }

func (n *noopRunner) Run(_ context.Context, c lifecycle.Cmd) (string, error) {
	n.calls = append(n.calls, c)
	return "", nil
}

type stubProbe struct {
	name string
	res  install.ProbeResult
}

func (s stubProbe) Name() string                              { return s.name }
func (s stubProbe) Probe(context.Context) install.ProbeResult { return s.res }

type installEnv struct {
	home, data string
	runner     *noopRunner
}

// swapInstall points the install commands at a temporary HOME and fakes.
func swapInstall(t *testing.T) *installEnv {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	e := &installEnv{home: home, data: filepath.Join(home, "Library", "Application Support", "ccl"), runner: &noopRunner{}}
	src := filepath.Join(t.TempDir(), "ccl-build")
	if err := os.WriteFile(src, []byte("#!binary\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	savedI, savedP, savedE := newInstaller, newProbers, getenv
	newInstaller = func() (*install.Installer, error) {
		return &install.Installer{
			Home: home, DataDir: e.data, Exe: src, Runner: e.runner,
			Agent: &hub.Agent{
				Dir: filepath.Join(home, "Library", "LaunchAgents"), Exe: install.BinaryPath(home),
				LogFile: filepath.Join(e.data, "logs", "x.log"), UID: 501, Home: home, Path: "/usr/bin", Runner: e.runner,
			},
			JobOpen: func() (bool, error) { return false, nil },
		}, nil
	}
	newProbers = func() ([]install.Prober, error) {
		return []install.Prober{
			stubProbe{"automation-terminal-window", install.ProbeResult{Status: install.StatusOK, Detail: "listed"}},
			stubProbe{"automation-hub-bash", install.ProbeResult{Status: install.StatusFail, Detail: "denied", Fix: "allow it"}},
		}, nil
	}
	getenv = func(string) string { return "" }
	t.Cleanup(func() { newInstaller, newProbers, getenv = savedI, savedP, savedE })
	return e
}

func TestReq001InstallCommandText(t *testing.T) {
	e := swapInstall(t)
	out, errOut, code := run("install")
	if code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	for _, want := range []string{
		"Installed ccl at " + install.BinaryPath(e.home), `signed with "-"`, "Hub folder:", "Hub agent:",
		"ok   automation-terminal-window: listed", "FAIL automation-hub-bash: denied", "fix: allow it",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestReq001InstallCommandJSONAndNoProbe(t *testing.T) {
	e := swapInstall(t)
	out, _, code := run("install", "--no-probe", "--json")
	var got struct {
		Binary, Identity string
		Probes           []probeLine
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("code %d, out %q, err %v", code, out, err)
	}
	if got.Binary != install.BinaryPath(e.home) || got.Identity != "-" || len(got.Probes) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestReq001InstallCommandUsesTheSigningVariable(t *testing.T) {
	e := swapInstall(t)
	getenv = func(k string) string {
		if k == "CCL_SIGN_ID" {
			return "Developer ID Application: A (T1)"
		}
		return ""
	}
	if _, _, code := run("install", "--no-probe"); code != 0 {
		t.Fatalf("code %d", code)
	}
	signed := false
	for _, c := range e.runner.calls {
		if strings.HasSuffix(c.Path, "codesign") && c.Args[2] == "Developer ID Application: A (T1)" {
			signed = true
		}
	}
	if !signed {
		t.Fatalf("calls %+v", e.runner.calls)
	}
}

func TestReq001InstallCommandRejectsBadInput(t *testing.T) {
	e := swapInstall(t)
	if _, _, code := run("install", "--bogus"); code != 2 {
		t.Fatalf("flag code %d", code)
	}
	getenv = func(string) string { return "a;b" }
	_, errOut, code := run("install")
	if code != 2 || !strings.Contains(errOut, "CCL_SIGN_ID") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if len(e.runner.calls) != 0 {
		t.Fatalf("ran %+v", e.runner.calls)
	}
}

func TestReq001InstallCommandReportsWiringFailures(t *testing.T) {
	swapInstall(t)
	newInstaller = func() (*install.Installer, error) { return nil, errors.New("no home") }
	if _, _, code := run("install"); code != 1 {
		t.Fatalf("installer code %d", code)
	}
	swapInstall(t)
	newProbers = func() ([]install.Prober, error) { return nil, errors.New("no probers") }
	if _, _, code := run("install"); code != 1 {
		t.Fatalf("probers code %d", code)
	}
}

func TestReq002UninstallCommand(t *testing.T) {
	e := swapInstall(t)
	if _, _, code := run("install", "--no-probe"); code != 0 {
		t.Fatalf("install code %d", code)
	}
	out, _, code := run("uninstall")
	if code != 0 || !strings.Contains(out, "Removed:") || !strings.Contains(out, "ccl") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if _, err := os.Stat(install.BinaryPath(e.home)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("binary remains: %v", err)
	}
	out, _, code = run("uninstall", "--json")
	var got struct{ Removed []string }
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || got.Removed == nil || len(got.Removed) != 0 {
		t.Fatalf("code %d, out %q", code, out)
	}
	out, _, _ = run("uninstall")
	if !strings.Contains(out, "Nothing to remove") {
		t.Fatalf("out %q", out)
	}
}

func TestReq002UninstallCommandErrors(t *testing.T) {
	swapInstall(t)
	if _, _, code := run("uninstall", "--all"); code != 2 {
		t.Fatalf("flag code %d", code)
	}
	if _, _, code := run("uninstall", "--keep-data"); code != 0 {
		t.Fatalf("keep-data code %d", code)
	}
	newInstaller = func() (*install.Installer, error) { return nil, errors.New("no home") }
	if _, _, code := run("uninstall"); code != 1 {
		t.Fatalf("wiring code %d", code)
	}
}

func TestReq004ProbeCommandWritesTheResult(t *testing.T) {
	e := swapInstall(t)
	savedL := probeLister
	t.Cleanup(func() { probeLister = savedL })
	probeLister = func() (terminal.Lister, error) { return &terminal.Fake{ListErr: terminal.ErrPermission}, nil }
	out := filepath.Join(install.ProbeDir(e.data), "a1.json")
	if _, errOut, code := run("probe", "terminal", "--out", out); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	r, err := install.ReadResult(out)
	if err != nil || r.Status != install.StatusFail || r.Fix != install.FixAutomation {
		t.Fatalf("result %+v, %v", r, err)
	}
}

func TestReq004ProbeCommandRejectsBadInput(t *testing.T) {
	e := swapInstall(t)
	savedL := probeLister
	t.Cleanup(func() { probeLister = savedL })
	probeLister = func() (terminal.Lister, error) { return &terminal.Fake{}, nil }
	for _, args := range [][]string{
		{"probe"},
		{"probe", "terminal"},
		{"probe", "other", "--out", "x"},
		{"probe", "terminal", "--out", filepath.Join(e.home, "elsewhere.json")},
	} {
		if _, _, code := run(args...); code != 2 {
			t.Errorf("%v: code %d", args, code)
		}
	}
	probeLister = func() (terminal.Lister, error) { return nil, errors.New("no terminal") }
	out := filepath.Join(install.ProbeDir(e.data), "a1.json")
	if _, _, code := run("probe", "terminal", "--out", out); code != 1 {
		t.Errorf("wiring code %d", code)
	}
}

func TestReq004ProbeIsHiddenFromHelp(t *testing.T) {
	out, _, _ := run("--help")
	if strings.Contains(out, "probe") || !strings.Contains(out, "install") || !strings.Contains(out, "uninstall") {
		t.Fatalf("help %q", out)
	}
}

func TestReq004DoctorProbeCheckFailsWithTheFix(t *testing.T) {
	swapInstall(t)
	if _, err := probeCheck("automation-terminal-window")(); err != nil {
		t.Fatalf("ok probe: %v", err)
	}
	level, fix := levelOf(second(probeCheck("automation-hub-bash")()))
	if level != LevelFail || fix != "allow it" {
		t.Fatalf("%s %q", level, fix)
	}
	if level, _ := levelOf(second(probeCheck("automation-missing")())); level != LevelFail {
		t.Fatalf("unknown probe: %s", level)
	}
	newProbers = func() ([]install.Prober, error) { return nil, errors.New("no probers") }
	if level, _ := levelOf(second(probeCheck("automation-hub-bash")())); level != LevelFail {
		t.Fatalf("wiring: %s", level)
	}
}

func TestReq003SystemCheckWrapperRunsOnTheRealHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	saved := doctorRunner
	t.Cleanup(func() { doctorRunner = saved })
	doctorRunner = &sysRunner{out: map[string]string{"claude auth status": "Logged in\n"}}
	detail, err := systemCheck(system.claudeAuth)()
	if err != nil || detail != "Logged in" {
		t.Fatalf("%q, %v", detail, err)
	}
	t.Setenv("HOME", "")
	if level, _ := levelOf(second(systemCheck(system.claudeAuth)())); level != LevelFail {
		t.Fatalf("no home: %s", level)
	}
}

func TestReq004DefaultWiringBuilds(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	inst, err := defaultInstaller()
	if err != nil || inst.Home == "" || inst.Agent == nil {
		t.Fatalf("installer %+v, %v", inst, err)
	}
	probers, err := defaultProbers()
	if err != nil || len(probers) != 3 {
		t.Fatalf("probers %v, %v", probers, err)
	}
	if l, err := defaultProbeLister(); err != nil || l == nil {
		t.Fatalf("lister %v, %v", l, err)
	}
	t.Setenv("HOME", "")
	if _, err := defaultInstaller(); err == nil {
		t.Error("expected an error with no home")
	}
	if _, err := defaultProbers(); err == nil {
		t.Error("expected an error with no home")
	}
	if _, err := defaultProbeLister(); err == nil {
		t.Error("expected an error with no home")
	}
}
