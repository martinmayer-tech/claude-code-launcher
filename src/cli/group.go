package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
)

const (
	groupUsage       = "usage: ccl group add {group} {project}... | list | remove {group}"
	groupAddUsage    = "usage: ccl group add {group} {project}..."
	groupListUsage   = "usage: ccl group list [--json]"
	groupRemoveUsage = "usage: ccl group remove {group}"
)

func init() {
	Register(Command{
		Name:    "group",
		Summary: "Add, list, or remove a group of projects that ccl open can open together",
		Run:     runGroup,
	})
}

func runGroup(ctx *Context, args []string) error {
	if len(args) == 0 {
		return printPage(ctx, "group", nil, false)
	}
	switch args[0] {
	case "add":
		return runGroupAdd(ctx, args[1:])
	case "list":
		return runGroupList(ctx, args[1:])
	case "remove":
		return runGroupRemove(ctx, args[1:])
	}
	return UsageErrorf("unknown group command %q. %s", args[0], groupUsage)
}

func runGroupAdd(ctx *Context, args []string) error {
	if len(args) < 2 {
		return UsageErrorf("%s", groupAddUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	name := args[0]
	err = store.AddGroup(name, args[1:])
	switch {
	case errors.Is(err, projects.ErrInvalidName):
		return UsageErrorf("%s", err.Error())
	case errors.Is(err, projects.ErrNotFound):
		return fmt.Errorf("%w. Run ccl project list", err)
	case errors.Is(err, projects.ErrGroupExists):
		return fmt.Errorf("%w. Run ccl group list", err)
	case err != nil:
		return err
	}
	members, err := store.Group(name)
	if err != nil {
		return err
	}
	text := fmt.Sprintf("Added group %s (%s). Run 'ccl open --group %s' to open it.", name, strings.Join(members, ", "), name)
	return ctx.Print(text, projects.Group{Name: name, Projects: members})
}

func runGroupList(ctx *Context, args []string) error {
	if len(args) != 0 {
		return UsageErrorf("%s", groupListUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	groups, err := store.Groups()
	if err != nil {
		return err
	}
	lines := make([]string, len(groups))
	for i, g := range groups {
		members := strings.Join(g.Projects, ", ")
		if members == "" {
			members = "(no projects)"
		}
		lines[i] = g.Name + "  " + members
	}
	text := strings.Join(lines, "\n")
	if text == "" {
		text = "no groups. Run ccl group add {group} {project}..."
	}
	return ctx.Print(text, map[string]any{"groups": groups})
}

func runGroupRemove(ctx *Context, args []string) error {
	if len(args) != 1 {
		return UsageErrorf("%s", groupRemoveUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	name := args[0]
	err = store.RemoveGroup(name)
	switch {
	case errors.Is(err, projects.ErrInvalidName):
		return UsageErrorf("%s", err.Error())
	case errors.Is(err, projects.ErrGroupNotFound):
		return fmt.Errorf("%w. Run ccl group list", err)
	case err != nil:
		return err
	}
	return ctx.Print("Removed group "+name+". The projects stay.", map[string]any{"removed": name})
}
