package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/install"
	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

// checkTimeout bounds each read-only system command.
const checkTimeout = 15 * time.Second

var brewPaths = []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"}

// sleepHeld matches a pmset assertion line that holds the Mac awake.
var sleepHeld = regexp.MustCompile(`(?m)^\s*(PreventUserIdleSystemSleep|PreventSystemSleep)\s+1\b`)

// system runs the read-only checks of the doctor. Tests inject the runner.
type system struct {
	Runner lifecycle.Runner
	Home   string
	// Exists reports whether a path exists.
	Exists func(string) bool
	// PathEnv is the PATH of the current process.
	PathEnv string
}

func defaultSystem() (system, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return system{}, err
	}
	return system{
		Runner: doctorRunner, Home: home, PathEnv: os.Getenv("PATH"),
		Exists: func(p string) bool { _, err := os.Stat(p); return err == nil },
	}, nil
}

// doctorRunner runs the commands of the doctor. Tests swap it.
var doctorRunner lifecycle.Runner = lifecycle.ExecRunner{}

func (s system) run(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	return s.Runner.Run(ctx, lifecycle.Cmd{Path: path, Args: args})
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(line)
}

func (s system) brew() string {
	for _, p := range brewPaths {
		if s.Exists(p) {
			return p
		}
	}
	return ""
}

func (s system) claudeCode() (string, error) {
	brew := s.brew()
	if brew == "" {
		return "", Fail("Homebrew is not installed", "Install Homebrew from https://brew.sh")
	}
	list, err := s.run(brew, "list", "--cask")
	if err != nil {
		return "", Fail("brew list failed: "+firstLine(list), "Run brew doctor")
	}
	cask := ""
	for _, name := range []string{"claude-code@latest", "claude-code"} {
		for _, line := range strings.Fields(list) {
			if line == name {
				cask = name
				break
			}
		}
		if cask != "" {
			break
		}
	}
	if cask == "" {
		return "", Fail("the Claude Code cask is not installed", "brew install --cask claude-code@latest")
	}
	version, err := s.run("claude", "--version")
	if err != nil {
		return "", Fail("claude is not on the PATH", "Open a new Terminal window, or run brew reinstall --cask "+cask)
	}
	return fmt.Sprintf("cask %s, claude %s", cask, firstLine(version)), nil
}

func (s system) claudeAuth() (string, error) {
	out, err := s.run("claude", "auth", "status")
	if err != nil {
		return "", Fail("Claude Code is not logged in: "+clipDetail(out), "claude auth login")
	}
	// Read only the login state and method, never the email or organisation.
	var status struct {
		LoggedIn   bool   `json:"loggedIn"`
		AuthMethod string `json:"authMethod"`
	}
	if json.Unmarshal([]byte(out), &status) == nil && status.LoggedIn && status.AuthMethod != "" {
		return "logged in with " + status.AuthMethod, nil
	}
	return firstLine(out), nil
}

func (s system) remoteControl() (string, error) {
	out, err := s.run("claude", "--help")
	if err != nil {
		return "", Warn("claude --help failed, so Remote Control availability is unknown", "Run claude --help and read the error")
	}
	if !strings.Contains(out, "remote-control") {
		return "", Warn("claude --help does not list remote-control", "Run brew upgrade --cask claude-code@latest, then sign in with claude auth login")
	}
	return "claude lists remote-control", nil
}

func (s system) sleepAssertion() (string, error) {
	out, err := s.run("/usr/bin/pmset", "-g", "assertions")
	if err != nil {
		return "", Warn("pmset failed, so the sleep state is unknown", "caffeinate -s")
	}
	if m := sleepHeld.FindStringSubmatch(out); m != nil {
		return m[1] + " is held", nil
	}
	return "", Warn("nothing keeps the Mac awake", "caffeinate -s")
}

func (s system) windowRestore() (string, error) {
	const fix = "defaults write com.apple.Terminal NSQuitAlwaysKeepsWindows -bool false"
	out, err := s.run("/usr/bin/defaults", "read", "com.apple.Terminal", "NSQuitAlwaysKeepsWindows")
	switch {
	case err != nil:
		return "", Warn("window restore is unset, so Terminal restores old windows beside the ones ccl reopens", fix)
	case strings.TrimSpace(out) == "0":
		return "Terminal does not restore old windows", nil
	}
	return "", Warn("Terminal restores old windows beside the ones ccl reopens", fix)
}

func (s system) installed() (string, error) {
	bin := install.BinaryPath(s.Home)
	plist := filepath.Join(s.Home, "Library", "LaunchAgents", "com.ccl.hub-supervisor.plist")
	if !s.Exists(bin) || !s.Exists(plist) {
		return "", Warn("ccl is not installed at "+bin, "Run ccl install")
	}
	binDir := filepath.Dir(bin)
	for _, p := range filepath.SplitList(s.PathEnv) {
		if p == binDir {
			return "installed at " + bin, nil
		}
	}
	return "", Warn(binDir+" is not on the PATH", `Add export PATH="$HOME/.local/bin:$PATH" to ~/.zshrc`)
}

// oldRepoConfig reports the repo config of ccl before 0.15.0. It checks that
// the file exists and never opens it. A missing file leaves the check out.
func (s system) oldRepoConfig() (string, error) {
	path := filepath.Join(s.Home, ".ccl", "repos.json")
	if !s.Exists(path) {
		return "", ErrSkipCheck
	}
	return "", Warn(path+" is unused. ccl no longer reads it", "Delete the file, then run ccl project add for each folder you open")
}

func clipDetail(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > 200 {
		return string(r[:200])
	}
	return s
}

// systemCheck wraps one system method as a doctor check.
func systemCheck(run func(system) (string, error)) func() (string, error) {
	return func() (string, error) {
		s, err := defaultSystem()
		if err != nil {
			return "", Fail(err.Error(), "Set HOME")
		}
		return run(s)
	}
}

// probeCheck runs one Automation probe as a doctor check.
func probeCheck(name string) func() (string, error) {
	return func() (string, error) {
		probers, err := newProbers()
		if err != nil {
			return "", Fail(err.Error(), "Run ccl install")
		}
		for _, p := range probers {
			if p.Name() != name {
				continue
			}
			r := p.Probe(context.Background())
			if r.Status != install.StatusOK {
				return "", Fail(r.Detail, r.Fix)
			}
			return r.Detail, nil
		}
		return "", Fail("no probe named "+name, "Report this as a bug")
	}
}

func init() {
	RegisterCheck(Check{Name: "claude-code", Run: systemCheck(system.claudeCode)})
	RegisterCheck(Check{Name: "claude-auth", Run: systemCheck(system.claudeAuth)})
	RegisterCheck(Check{Name: "remote-control", Run: systemCheck(system.remoteControl)})
	RegisterCheck(Check{Name: "sleep-assertion", Run: systemCheck(system.sleepAssertion)})
	RegisterCheck(Check{Name: "window-restore", Run: systemCheck(system.windowRestore)})
	RegisterCheck(Check{Name: "install", Run: systemCheck(system.installed)})
	RegisterCheck(Check{Name: "old-repo-config", Run: systemCheck(system.oldRepoConfig)})
	for _, name := range []string{"automation-terminal-window", "automation-hub-bash", "automation-launchd"} {
		RegisterCheck(Check{Name: name, Run: probeCheck(name)})
	}
}
