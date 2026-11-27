package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/install"
	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

// sysRunner answers each command line from a table.
type sysRunner struct {
	out map[string]string
	err map[string]error
}

func (r *sysRunner) Run(_ context.Context, c lifecycle.Cmd) (string, error) {
	key := filepath.Base(c.Path) + " " + strings.Join(c.Args, " ")
	if _, ok := r.out[key]; !ok {
		if _, bad := r.err[key]; !bad {
			return "", errors.New("unexpected command " + key)
		}
	}
	return r.out[key], r.err[key]
}

func levelOf(err error) (string, string) {
	if err == nil {
		return LevelOK, ""
	}
	var ce *CheckError
	if errors.As(err, &ce) {
		return ce.Level, ce.Fix
	}
	return LevelFail, ""
}

func sys(r *sysRunner) system {
	return system{Runner: r, Home: "/home/t", Exists: func(p string) bool { return strings.HasSuffix(p, "/brew") }, PathEnv: "/usr/bin"}
}

func TestReq003ClaudeCodeCheck(t *testing.T) {
	good := &sysRunner{out: map[string]string{
		"brew list --cask": "git\nclaude-code@latest\n",
		"claude --version": "2.1.4 (Claude Code)\n",
	}}
	detail, err := sys(good).claudeCode()
	if err != nil || !strings.Contains(detail, "claude-code@latest") || !strings.Contains(detail, "2.1.4") {
		t.Fatalf("good: %q, %v", detail, err)
	}
	noCask := &sysRunner{out: map[string]string{"brew list --cask": "git\n"}}
	if level, fix := levelOf(second(sys(noCask).claudeCode())); level != LevelFail || !strings.Contains(fix, "brew install --cask") {
		t.Fatalf("no cask: %s %q", level, fix)
	}
	noClaude := &sysRunner{
		out: map[string]string{"brew list --cask": "claude-code\n"},
		err: map[string]error{"claude --version": errors.New("not found")},
	}
	if level, _ := levelOf(second(sys(noClaude).claudeCode())); level != LevelFail {
		t.Fatalf("no claude: %s", level)
	}
	s := sys(good)
	s.Exists = func(string) bool { return false }
	if level, fix := levelOf(second(s.claudeCode())); level != LevelFail || fix == "" {
		t.Fatalf("no brew: %s %q", level, fix)
	}
	brewFails := &sysRunner{err: map[string]error{"brew list --cask": errors.New("boom")}}
	if level, _ := levelOf(second(sys(brewFails).claudeCode())); level != LevelFail {
		t.Fatalf("brew fails: %s", level)
	}
}

func second(_ string, err error) error { return err }

func TestReq003ClaudeAuthCheck(t *testing.T) {
	ok := &sysRunner{out: map[string]string{"claude auth status": "Logged in as a@b.c\n"}}
	if _, err := sys(ok).claudeAuth(); err != nil {
		t.Fatal(err)
	}
	bad := &sysRunner{out: map[string]string{"claude auth status": "Not logged in"}, err: map[string]error{"claude auth status": errors.New("exit 1")}}
	level, fix := levelOf(second(sys(bad).claudeAuth()))
	if level != LevelFail || fix != "claude auth login" {
		t.Fatalf("%s %q", level, fix)
	}
}

// TestReq002ClaudeAuthDetailFromJSON checks that the detail reads the JSON fields and never prints the email.
func TestReq002ClaudeAuthDetailFromJSON(t *testing.T) {
	out := "{\n  \"loggedIn\": true,\n  \"authMethod\": \"claude.ai\",\n  \"apiProvider\": \"firstParty\",\n  \"email\": \"a@b.c\",\n  \"orgName\": \"Org\"\n}\n"
	r := &sysRunner{out: map[string]string{"claude auth status": out}}
	detail, err := sys(r).claudeAuth()
	if err != nil {
		t.Fatal(err)
	}
	if detail != "logged in with claude.ai" {
		t.Fatalf("detail: %q", detail)
	}
}

func TestReq003RemoteControlCheck(t *testing.T) {
	ok := &sysRunner{out: map[string]string{"claude --help": "Commands:\n  remote-control  Serve this session\n"}}
	if _, err := sys(ok).remoteControl(); err != nil {
		t.Fatal(err)
	}
	for _, r := range []*sysRunner{
		{out: map[string]string{"claude --help": "Commands:\n  mcp\n"}},
		{err: map[string]error{"claude --help": errors.New("not found")}},
	} {
		if level, fix := levelOf(second(sys(r).remoteControl())); level != LevelWarn || fix == "" {
			t.Fatalf("%s %q", level, fix)
		}
	}
}

func TestReq003SleepAssertionCheck(t *testing.T) {
	held := "Assertion status system-wide:\n   PreventUserIdleSystemSleep     1\n   PreventSystemSleep             0\n"
	if _, err := sys(&sysRunner{out: map[string]string{"pmset -g assertions": held}}).sleepAssertion(); err != nil {
		t.Fatal(err)
	}
	system := "   PreventUserIdleSystemSleep     0\n   PreventSystemSleep             1\n"
	if _, err := sys(&sysRunner{out: map[string]string{"pmset -g assertions": system}}).sleepAssertion(); err != nil {
		t.Fatal(err)
	}
	none := "   PreventUserIdleSystemSleep     0\n   PreventSystemSleep             0\n"
	level, fix := levelOf(second(sys(&sysRunner{out: map[string]string{"pmset -g assertions": none}}).sleepAssertion()))
	if level != LevelWarn || fix != "caffeinate -s" {
		t.Fatalf("%s %q", level, fix)
	}
	level, _ = levelOf(second(sys(&sysRunner{err: map[string]error{"pmset -g assertions": errors.New("x")}}).sleepAssertion()))
	if level != LevelWarn {
		t.Fatalf("pmset error: %s", level)
	}
}

func TestReq003WindowRestoreCheck(t *testing.T) {
	key := "defaults read com.apple.Terminal NSQuitAlwaysKeepsWindows"
	if _, err := sys(&sysRunner{out: map[string]string{key: "0\n"}}).windowRestore(); err != nil {
		t.Fatal(err)
	}
	for _, r := range []*sysRunner{
		{out: map[string]string{key: "1\n"}},
		{out: map[string]string{key: "does not exist"}, err: map[string]error{key: errors.New("exit 1")}},
	} {
		if level, fix := levelOf(second(sys(r).windowRestore())); level != LevelWarn || !strings.Contains(fix, "defaults write") {
			t.Fatalf("%s %q", level, fix)
		}
	}
}

func TestReq003InstallCheck(t *testing.T) {
	home := t.TempDir()
	s := system{Home: home, Exists: func(p string) bool { _, err := os.Stat(p); return err == nil }, PathEnv: "/usr/bin"}
	if level, fix := levelOf(second(s.installed())); level != LevelWarn || fix != "Run ccl install" {
		t.Fatalf("missing: %s %q", level, fix)
	}
	for _, p := range []string{install.BinaryPath(home), filepath.Join(home, "Library", "LaunchAgents", "com.ccl.hub-supervisor.plist")} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if level, fix := levelOf(second(s.installed())); level != LevelWarn || !strings.Contains(fix, "PATH") {
		t.Fatalf("path: %s %q", level, fix)
	}
	s.PathEnv = "/usr/bin:" + filepath.Join(home, ".local", "bin")
	if _, err := s.installed(); err != nil {
		t.Fatal(err)
	}
}

func TestReq003DoctorRegistersTheSystemChecks(t *testing.T) {
	for _, name := range []string{
		"claude-code", "claude-auth", "remote-control", "sleep-assertion", "window-restore", "install",
		"automation-terminal-window", "automation-hub-bash", "automation-launchd",
	} {
		if _, ok := checks[name]; !ok {
			t.Errorf("check %s is not registered", name)
		}
	}
}

func TestReq004OldRepoConfigWarns(t *testing.T) {
	s := sys(&sysRunner{})
	want := "/home/t/.ccl/repos.json"
	s.Exists = func(p string) bool { return p == want }
	detail, err := s.oldRepoConfig()
	level, fix := levelOf(err)
	if detail != "" || level != LevelWarn || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "no longer reads it") || !strings.Contains(fix, "ccl project add") {
		t.Fatalf("detail %q, level %s, err %v, fix %q", detail, level, err, fix)
	}
}

func TestReq004NoOldRepoConfigLeavesTheCheckOut(t *testing.T) {
	s := sys(&sysRunner{})
	s.Exists = func(string) bool { return false }
	if _, err := s.oldRepoConfig(); !errors.Is(err, ErrSkipCheck) {
		t.Fatalf("err %v, want ErrSkipCheck", err)
	}
	withChecks(t, Check{Name: "kept", Run: pass("fine")}, Check{Name: "quiet", Run: func() (string, error) { return "", ErrSkipCheck }})
	out, _, code := run("doctor")
	if code != 0 || strings.Contains(out, "quiet") || !strings.Contains(out, "kept") {
		t.Fatalf("code %d, stdout %q", code, out)
	}
}
