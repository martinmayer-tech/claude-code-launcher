package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const openUsage = "usage: ccl open {project} [--name {name}]"

// newOpener is a variable so tests can swap it.
var newOpener = defaultOpener

func init() {
	Register(Command{
		Name:    "open",
		Summary: "Open a Claude Code session in a project, with Remote Control when the project setting is on",
		Run:     runOpen,
	})
}

// defaultOpener wires the real terminal and registry.
func defaultOpener() (*sessions.Opener, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &sessions.Opener{
		Terminal: &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")},
		Registry: registry.Open(dir),
	}, nil
}

// parseOpenArgs splits the arguments into the project name and the --name value.
func parseOpenArgs(args []string) (project, name string, err error) {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--name":
			if i+1 >= len(args) {
				return "", "", UsageErrorf("--name needs a value. %s", openUsage)
			}
			i++
			name = args[i]
		case strings.HasPrefix(a, "--name="):
			name = strings.TrimPrefix(a, "--name=")
		case strings.HasPrefix(a, "-"):
			return "", "", UsageErrorf("unknown flag %q. %s", a, openUsage)
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		return "", "", UsageErrorf("%s", openUsage)
	}
	return pos[0], name, nil
}

// projectByName finds the project of that name. A name that fails the name
// rule is a usage error. A name that no project has fails and names
// ccl project add.
func projectByName(arg string) (projects.Project, error) {
	store, err := projectStore()
	if err != nil {
		return projects.Project{}, err
	}
	p, err := store.Get(arg)
	switch {
	case errors.Is(err, projects.ErrInvalidName):
		return projects.Project{}, UsageErrorf("%q is not a project name. Run ccl project list to see the names", arg)
	case errors.Is(err, projects.ErrNotFound):
		return projects.Project{}, fmt.Errorf("no project named %q. Run ccl project add {path} to add one, or ccl project list to see the names", arg)
	}
	return p, err
}

func runOpen(ctx *Context, args []string) error {
	arg, name, err := parseOpenArgs(args)
	if err != nil {
		return err
	}
	project, err := projectByName(arg)
	if err != nil {
		return err
	}
	o, err := newOpener()
	if err != nil {
		return err
	}
	res, err := o.Open(context.Background(), sessions.Request{Repo: project.Path, Name: name, RemoteControl: project.RemoteControl})
	if errors.Is(err, sessions.ErrInvalidName) {
		return UsageErrorf("%s", err.Error())
	}
	if err != nil {
		return err
	}
	text := fmt.Sprintf("Opened session %s (%s) in window %s. The session awaits folder trust. Answer the prompt in the window.", res.Name, res.SessionID, res.Window.ID)
	return ctx.Print(text, map[string]any{
		"name":        res.Name,
		"sessionId":   res.SessionID,
		"windowId":    res.Window.ID,
		"awaitsTrust": res.AwaitsTrust,
	})
}
