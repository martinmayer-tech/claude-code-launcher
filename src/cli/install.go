package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/hub"
	"github.com/martinmayer-tech/claude-code-launcher/src/install"
	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const (
	installUsage   = "usage: ccl install [--no-probe] [--json]"
	uninstallUsage = "usage: ccl uninstall [--keep-data] [--json]"
	probeUsage     = "usage: ccl probe terminal --out {file}"
	signIDVar      = "CCL_SIGN_ID"
)

// The next four variables let tests swap the real wiring.
var (
	newInstaller = defaultInstaller
	newProbers   = defaultProbers
	probeLister  = defaultProbeLister
	getenv       = os.Getenv
)

func init() {
	Register(Command{
		Name:    "install",
		Summary: "Place a signed ccl, set up the hub, and test the Terminal Automation grant",
		Run:     runInstall,
	})
	Register(Command{
		Name:    "uninstall",
		Summary: "Remove ccl, the hub agent, and the data folder",
		Run:     runUninstall,
	})
	Register(Command{Name: "probe", Summary: "Probe the Terminal Automation grant", Hidden: true, Run: runProbe})
}

func selfPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// defaultInstaller wires the real home, data folder, and launchd.
func defaultInstaller() (*install.Installer, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	exe, err := selfPath()
	if err != nil {
		return nil, err
	}
	runner := lifecycle.ExecRunner{}
	return &install.Installer{
		Home: home, DataDir: dir, Exe: exe, Runner: runner,
		Agent: &hub.Agent{
			Dir: filepath.Join(home, "Library", "LaunchAgents"), Exe: install.BinaryPath(home),
			LogFile: filepath.Join(dir, "logs", "hub-supervisor.log"),
			UID:     currentUID(), Home: home, Path: jobPath, Runner: runner,
		},
		JobOpen: func() (bool, error) { return lifecycle.JobOpen(dir) },
	}, nil
}

// defaultProbers wires the three probes. They run the installed binary when it exists.
func defaultProbers() ([]install.Prober, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	exe := install.BinaryPath(home)
	if _, err := os.Stat(exe); err != nil {
		if exe, err = selfPath(); err != nil {
			return nil, err
		}
	}
	env := install.Env{DataDir: dir, Exe: exe}
	runner := lifecycle.ExecRunner{}
	return []install.Prober{
		&install.TerminalWindowProbe{Env: env, Term: &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")}},
		&install.HubBashProbe{Env: env, Runner: runner, HubDir: filepath.Join(dir, "hub")},
		&install.LaunchdProbe{Env: env, Runner: runner, UID: currentUID(), Home: home, Path: jobPath},
	}, nil
}

func defaultProbeLister() (terminal.Lister, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")}, nil
}

type probeLine struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

func probeText(l probeLine) string {
	label := "ok  "
	if l.Status != install.StatusOK {
		label = "FAIL"
	}
	text := fmt.Sprintf("%s %s: %s", label, l.Name, l.Detail)
	if l.Fix != "" {
		text += "\n     fix: " + l.Fix
	}
	return text
}

func runInstall(ctx *Context, args []string) error {
	noProbe := false
	for _, a := range args {
		if a != "--no-probe" {
			return UsageErrorf("%s", installUsage)
		}
		noProbe = true
	}
	inst, err := newInstaller()
	if err != nil {
		return err
	}
	inst.SignID = getenv(signIDVar)
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	res, err := inst.Install(runCtx)
	if errors.Is(err, install.ErrBadIdentity) {
		return UsageErrorf("%s holds characters that are not allowed. Use letters, digits, spaces, and . _ ( ) @ : -", signIDVar)
	}
	if err != nil {
		return err
	}
	lines := []probeLine{}
	if !noProbe {
		probers, err := newProbers()
		if err != nil {
			return err
		}
		for _, p := range probers {
			r := p.Probe(runCtx)
			lines = append(lines, probeLine{Name: p.Name(), Status: r.Status, Detail: r.Detail, Fix: r.Fix})
		}
	}
	text := []string{
		fmt.Sprintf("Installed ccl at %s, signed with %q.", res.Binary, res.Identity),
		"Hub folder: " + res.HubDir,
		"Hub agent: " + res.Agent,
	}
	for _, l := range lines {
		text = append(text, probeText(l))
	}
	return ctx.Print(strings.Join(text, "\n"), map[string]any{
		"binary": res.Binary, "identity": res.Identity, "hubDir": res.HubDir, "agent": res.Agent, "probes": lines,
	})
}

func runUninstall(ctx *Context, args []string) error {
	keep := false
	for _, a := range args {
		if a != "--keep-data" {
			return UsageErrorf("%s", uninstallUsage)
		}
		keep = true
	}
	inst, err := newInstaller()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	res, err := inst.Uninstall(runCtx, keep)
	if err != nil {
		return err
	}
	text := "Nothing to remove."
	if len(res.Removed) > 0 {
		text = "Removed:\n  " + strings.Join(res.Removed, "\n  ")
	}
	if res.Removed == nil {
		res.Removed = []string{}
	}
	return ctx.Print(text, res)
}

func runProbe(ctx *Context, args []string) error {
	if len(args) != 3 || args[0] != "terminal" || args[1] != "--out" {
		return UsageErrorf("%s", probeUsage)
	}
	dir, err := registry.DefaultDir()
	if err != nil {
		return err
	}
	if err := install.CheckOut(dir, args[2]); err != nil {
		return UsageErrorf("%v", err)
	}
	l, err := probeLister()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := install.RunTerminalProbe(runCtx, l, args[2]); err != nil {
		return err
	}
	return ctx.Print("Wrote the probe result.", map[string]string{"out": args[2]})
}
