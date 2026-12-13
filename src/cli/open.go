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

const openUsage = "usage: ccl open {project} [--name {name}] | ccl open --group {group}"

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

// openArgs is what the arguments of ccl open ask for: one project, or a group
// when isGroup is true.
type openArgs struct {
	project, name, group string
	isGroup              bool
}

// parseOpenArgs splits the arguments into the project name and the flag values.
func parseOpenArgs(args []string) (openArgs, error) {
	var out openArgs
	var pos []string
	var hasName bool
	for i := 0; i < len(args); i++ {
		flag, value, inline := strings.Cut(args[i], "=")
		if flag != "--name" && flag != "--group" {
			if strings.HasPrefix(args[i], "-") {
				return openArgs{}, UsageErrorf("unknown flag %q. %s", args[i], openUsage)
			}
			pos = append(pos, args[i])
			continue
		}
		if !inline {
			if i+1 >= len(args) {
				return openArgs{}, UsageErrorf("%s needs a value. %s", flag, openUsage)
			}
			i++
			value = args[i]
		}
		if flag == "--name" {
			out.name, hasName = value, true
		} else {
			out.group, out.isGroup = value, true
		}
	}
	switch {
	case out.isGroup && hasName:
		return openArgs{}, UsageErrorf("--name does not work with --group. %s", openUsage)
	case out.isGroup && len(pos) == 0:
		return out, nil
	case out.isGroup || len(pos) != 1:
		return openArgs{}, UsageErrorf("%s", openUsage)
	}
	out.project = pos[0]
	return out, nil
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

// openProject opens one session in the project's folder.
func openProject(o *sessions.Opener, project projects.Project, name string) (sessions.Result, error) {
	return o.Open(context.Background(), sessions.Request{Repo: project.Path, Name: name, RemoteControl: project.RemoteControl})
}

func openedText(res sessions.Result) string {
	return fmt.Sprintf("Opened session %s (%s) in window %s. The session awaits folder trust. Answer the prompt in the window.", res.Name, res.SessionID, res.Window.ID)
}

func openedObject(res sessions.Result) map[string]any {
	return map[string]any{
		"name":        res.Name,
		"sessionId":   res.SessionID,
		"windowId":    res.Window.ID,
		"awaitsTrust": res.AwaitsTrust,
	}
}

func runOpen(ctx *Context, args []string) error {
	parsed, err := parseOpenArgs(args)
	if err != nil {
		return err
	}
	if parsed.isGroup {
		return runOpenGroup(ctx, parsed.group)
	}
	project, err := projectByName(parsed.project)
	if err != nil {
		return err
	}
	o, err := newOpener()
	if err != nil {
		return err
	}
	res, err := openProject(o, project, parsed.name)
	if errors.Is(err, sessions.ErrInvalidName) {
		return UsageErrorf("%s", err.Error())
	}
	if err != nil {
		return err
	}
	return ctx.Print(openedText(res), openedObject(res))
}

// runOpenGroup opens one session in each project of the group, in the saved
// order. A failed open prints its project and the rest still open.
func runOpenGroup(ctx *Context, group string) error {
	store, err := projectStore()
	if err != nil {
		return err
	}
	members, err := store.Group(group)
	switch {
	case errors.Is(err, projects.ErrInvalidName):
		return UsageErrorf("%s", err.Error())
	case errors.Is(err, projects.ErrGroupNotFound):
		return fmt.Errorf("%w. Run ccl group list", err)
	case err != nil:
		return err
	case len(members) == 0:
		return fmt.Errorf("group %q has no projects. Run ccl group remove %s, then ccl group add", group, group)
	}
	o, err := newOpener()
	if err != nil {
		return err
	}
	opened, failures := []map[string]any{}, []map[string]string{}
	for _, member := range members {
		var res sessions.Result
		project, err := projectByName(member)
		if err == nil {
			res, err = openProject(o, project, "")
		}
		if err != nil {
			failures = append(failures, map[string]string{"project": member, "error": err.Error()})
			if !ctx.JSON {
				_, _ = fmt.Fprintf(ctx.Stderr, "ccl: %s: %s\n", member, err)
			}
			continue
		}
		object := openedObject(res)
		object["project"] = member
		opened = append(opened, object)
		if !ctx.JSON {
			if err := ctx.Print(openedText(res), nil); err != nil {
				return err
			}
		}
	}
	if ctx.JSON {
		if err := ctx.Print("", map[string]any{"group": group, "sessions": opened, "failures": failures}); err != nil {
			return err
		}
	}
	if len(failures) > 0 {
		return ErrReported
	}
	return nil
}
