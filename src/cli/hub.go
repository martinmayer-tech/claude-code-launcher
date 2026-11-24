package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/martinmayer-tech/claude-code-launcher/src/hub"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const hubUsage = "usage: ccl hub start"

// newHubStarter is a variable so tests can swap it.
var newHubStarter = defaultHubStarter

func init() {
	Register(Command{
		Name:    "hub",
		Summary: "Start the hub session that coordinates the other sessions",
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
		StatusFile: filepath.Join(dir, "update-status.json"),
	}, nil
}

func runHub(ctx *Context, args []string) error {
	if len(args) != 1 || args[0] != "start" {
		return UsageErrorf("%s", hubUsage)
	}
	s, err := newHubStarter()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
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
