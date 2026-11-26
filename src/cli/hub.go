package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/martinmayer-tech/claude-code-launcher/src/hub"
	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const hubUsage = "usage: ccl hub start | ensure | agent install | agent remove"

// The next three variables let tests swap the real wiring.
var (
	newHubStarter    = defaultHubStarter
	newHubSupervisor = defaultHubSupervisor
	newHubAgent      = defaultHubAgent
)

func init() {
	Register(Command{
		Name:    "hub",
		Summary: "Start or supervise the hub session that coordinates the other sessions",
		Run:     runHub,
	})
}

// defaultHubStarter wires the real terminal, registry, and process list.
func defaultHubStarter() (*hub.Starter, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &hub.Starter{
		Terminal:   &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")},
		Registry:   registry.Open(dir),
		Procs:      resume.NewProcesses(),
		Dir:        filepath.Join(dir, "hub"),
		StatusFile: lifecycle.StatusPath(dir),
		HealthDir:  dir,
	}, nil
}

// defaultHubSupervisor wires the real hub, the lifecycle lock, and the job file.
func defaultHubSupervisor() (*hub.Supervisor, error) {
	st, err := newHubStarter()
	if err != nil {
		return nil, err
	}
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &hub.Supervisor{
		Hub: st, Dir: dir,
		Lock:    func() (func(), error) { return lifecycle.TakeLock(dir) },
		JobOpen: func() (bool, error) { return lifecycle.JobOpen(dir) },
	}, nil
}

// defaultHubAgent wires the launch agent for the current user and binary.
func defaultHubAgent() (*hub.Agent, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return &hub.Agent{
		Dir:     filepath.Join(home, "Library", "LaunchAgents"),
		Exe:     exe,
		LogFile: filepath.Join(dir, "logs", "hub-supervisor.log"),
		UID:     currentUID(), Home: home, Path: jobPath, Runner: lifecycle.ExecRunner{},
	}, nil
}

func runHub(ctx *Context, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "start":
		return runHubStart(ctx)
	case len(args) == 1 && args[0] == "ensure":
		return runHubEnsure(ctx)
	case len(args) == 2 && args[0] == "agent" && (args[1] == "install" || args[1] == "remove"):
		return runHubAgent(ctx, args[1])
	}
	return UsageErrorf("%s", hubUsage)
}

func runHubEnsure(ctx *Context) error {
	sup, err := newHubSupervisor()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	res, err := sup.Ensure(runCtx)
	if err != nil {
		return err
	}
	var text string
	switch res.Action {
	case hub.ActionRunning:
		text = "The hub runs. No window opened."
	case hub.ActionSkipped:
		text = fmt.Sprintf("Skipped: %s. No window opened.", res.Reason)
	case hub.ActionStopped:
		text = "The supervisor stopped after 3 failed hub starts. No window opened. Run `ccl hub start` to restart it."
	default:
		text = fmt.Sprintf("Started the hub session %s in window %s.", res.SessionID, res.WindowID)
	}
	return ctx.Print(text, map[string]any{
		"action":    string(res.Action),
		"reason":    res.Reason,
		"sessionId": res.SessionID,
		"windowId":  res.WindowID,
	})
}

func runHubAgent(ctx *Context, sub string) error {
	a, err := newHubAgent()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	done, text := "installed", "Installed the hub supervisor agent at %s."
	run := a.Install
	if sub == "remove" {
		done, text, run = "removed", "Removed the hub supervisor agent at %s.", a.Remove
	}
	if err := run(runCtx); err != nil {
		return err
	}
	return ctx.Print(fmt.Sprintf(text, a.PlistPath()), map[string]any{"plist": a.PlistPath(), "done": done})
}

func runHubStart(ctx *Context) error {
	s, err := newHubStarter()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := s.ClearStopped(); err != nil {
		return err
	}
	res, err := s.Start(runCtx)
	if err != nil {
		return err
	}
	var text string
	switch {
	case res.AlreadyRunning:
		text = fmt.Sprintf("The hub already runs as session %s. No window opened.", res.SessionID)
	case res.Resumed:
		text = fmt.Sprintf("Resumed the hub session %s in window %s.", res.SessionID, res.Window.ID)
	default:
		text = fmt.Sprintf("Started the hub session %s in window %s.", res.SessionID, res.Window.ID)
	}
	if res.UpdateStatus != "" {
		text += "\nUpdate status: " + res.UpdateStatus
	}
	return ctx.Print(text, map[string]any{
		"name":           res.Name,
		"sessionId":      res.SessionID,
		"windowId":       res.Window.ID,
		"resumed":        res.Resumed,
		"alreadyRunning": res.AlreadyRunning,
		"updateStatus":   res.UpdateStatus,
	})
}
