package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/repos"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const openUsage = "usage: ccl open {repo} [--name {name}]"

// newOpener is a variable so tests can swap it.
var newOpener = defaultOpener

func init() {
	Register(Command{
		Name:    "open",
		Summary: "Open a Claude Code session in a repo, with Remote Control when the project setting is on",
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

// parseOpenArgs splits the arguments into the repo and the --name value.
func parseOpenArgs(args []string) (repo, name string, err error) {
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

// isPathArg reports whether the repo argument names a folder, not a short name.
func isPathArg(arg string) bool {
	return strings.Contains(arg, "/") || strings.HasPrefix(arg, "~") || strings.HasPrefix(arg, ".")
}

// openRepoFolder turns the repo argument into a folder.
func openRepoFolder(arg string) (string, error) {
	if isPathArg(arg) {
		return repoFromPath(arg)
	}
	_, list, err := catalogue()
	if err != nil {
		return "", err
	}
	r, err := repos.Resolve(list, arg)
	if errors.Is(err, repos.ErrInvalidName) {
		return "", UsageErrorf("%s", err.Error())
	}
	if err != nil {
		return "", err
	}
	return r.Path, nil
}

func runOpen(ctx *Context, args []string) error {
	arg, name, err := parseOpenArgs(args)
	if err != nil {
		return err
	}
	repo, err := openRepoFolder(arg)
	if err != nil {
		return err
	}
	o, err := newOpener()
	if err != nil {
		return err
	}
	res, err := o.Open(context.Background(), sessions.Request{Repo: repo, Name: name, RemoteControl: remoteControlFor(repo)})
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
