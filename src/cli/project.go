package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
)

const (
	projectUsage       = "usage: ccl project add {path} [--name {name}] | list | remove {name} | set {name} remote-control on|off"
	projectAddUsage    = "usage: ccl project add {path} [--name {name}]"
	projectListUsage   = "usage: ccl project list [--json]"
	projectRemoveUsage = "usage: ccl project remove {name}"
	projectSetUsage    = "usage: ccl project set {name} remote-control on|off"
)

// projectHome and projectDataDir are variables so tests can replace them.
var (
	projectHome    = os.UserHomeDir
	projectDataDir = registry.DefaultDir
)

func init() {
	Register(Command{
		Name:    "project",
		Summary: "Add, list, remove, or set up a project: a local folder that Claude Code trusts",
		Run:     runProject,
	})
}

func projectStore() (*projects.Store, error) {
	dir, err := projectDataDir()
	if err != nil {
		return nil, err
	}
	return &projects.Store{Dir: filepath.Join(dir, "projects")}, nil
}

func runProject(ctx *Context, args []string) error {
	if len(args) == 0 {
		return UsageErrorf("%s", projectUsage)
	}
	switch args[0] {
	case "add":
		return runProjectAdd(ctx, args[1:])
	case "list":
		return runProjectList(ctx, args[1:])
	case "remove":
		return runProjectRemove(ctx, args[1:])
	case "set":
		return runProjectSet(ctx, args[1:])
	}
	return UsageErrorf("unknown project command %q. %s", args[0], projectUsage)
}

// parseProjectAddArgs splits the arguments into the folder and the --name value.
func parseProjectAddArgs(args []string) (path, name string, err error) {
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--name":
			if i+1 >= len(args) {
				return "", "", UsageErrorf("--name needs a value. %s", projectAddUsage)
			}
			i++
			name = args[i]
		case strings.HasPrefix(a, "--name="):
			name = strings.TrimPrefix(a, "--name=")
		case strings.HasPrefix(a, "-"):
			return "", "", UsageErrorf("unknown flag %q. %s", a, projectAddUsage)
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		return "", "", UsageErrorf("%s", projectAddUsage)
	}
	return pos[0], name, nil
}

// projectFolder turns the path argument into an absolute folder that exists.
func projectFolder(arg, home string) (string, error) {
	switch {
	case arg == "~":
		arg = home
	case strings.HasPrefix(arg, "~/"):
		arg = filepath.Join(home, arg[2:])
	}
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a folder", abs)
	}
	return abs, nil
}

func runProjectAdd(ctx *Context, args []string) error {
	arg, name, err := parseProjectAddArgs(args)
	if err != nil {
		return err
	}
	home, err := projectHome()
	if err != nil {
		return err
	}
	folder, err := projectFolder(arg, home)
	if err != nil {
		return err
	}
	if name == "" {
		name = filepath.Base(folder)
	}
	if !projects.ValidName(name) {
		return UsageErrorf("invalid project name %q. Pass --name with letters, digits, dot, underscore, or hyphen. %s", name, projectAddUsage)
	}
	if err := projects.CheckTrusted(projects.ClaudeJSONPath(home), folder); err != nil {
		return err
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	if err := store.Add(name, folder); err != nil {
		return err
	}
	o, err := newOpener()
	if err != nil {
		return openFailed(name, err)
	}
	res, err := o.Open(context.Background(), sessions.Request{Repo: folder, Name: name})
	if err != nil {
		return openFailed(name, err)
	}
	text := fmt.Sprintf("Added project %s (%s). Opened session %s (%s) in window %s.", name, folder, res.Name, res.SessionID, res.Window.ID)
	return ctx.Print(text, map[string]any{
		"name":      name,
		"path":      folder,
		"sessionId": res.SessionID,
		"windowId":  res.Window.ID,
	})
}

// openFailed reports an open failure. The project stays on disk.
func openFailed(name string, err error) error {
	return fmt.Errorf("project %q is added, but the first session did not open: %w", name, err)
}

func runProjectList(ctx *Context, args []string) error {
	if len(args) != 0 {
		return UsageErrorf("%s", projectListUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	list, err := store.List()
	if err != nil {
		return err
	}
	lines := make([]string, len(list))
	for i, p := range list {
		lines[i] = p.Name + "  " + p.Path + "  remote-control " + onOff(p.RemoteControl)
	}
	text := strings.Join(lines, "\n")
	if text == "" {
		text = "no projects. Run ccl project add {path}."
	}
	return ctx.Print(text, map[string]any{"projects": list})
}

func runProjectRemove(ctx *Context, args []string) error {
	if len(args) != 1 {
		return UsageErrorf("%s", projectRemoveUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	name := args[0]
	err = store.Remove(name)
	switch {
	case errors.Is(err, projects.ErrInvalidName):
		return UsageErrorf("%s", err.Error())
	case errors.Is(err, projects.ErrNotFound):
		return fmt.Errorf("%w. Run ccl project list", err)
	case err != nil:
		return err
	}
	return ctx.Print("Removed project "+name+". The folder is untouched.", map[string]any{"removed": name})
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// remoteControlFor reports the Remote Control setting of the project whose
// folder is repo. A folder with no project, or a store that fails to read,
// counts as off, so a fault never turns Remote Control on.
func remoteControlFor(repo string) bool {
	store, err := projectStore()
	if err != nil {
		return false
	}
	p, ok, err := store.ByPath(repo)
	return err == nil && ok && p.RemoteControl
}

func runProjectSet(ctx *Context, args []string) error {
	if len(args) != 3 || args[1] != "remote-control" || (args[2] != "on" && args[2] != "off") {
		return UsageErrorf("%s", projectSetUsage)
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	name, on := args[0], args[2] == "on"
	err = store.SetRemoteControl(name, on)
	switch {
	case errors.Is(err, projects.ErrInvalidName):
		return UsageErrorf("%s", err.Error())
	case errors.Is(err, projects.ErrNotFound):
		return fmt.Errorf("%w. Run ccl project list", err)
	case err != nil:
		return err
	}
	text := fmt.Sprintf("Project %s: remote-control %s. The next open or resume uses it.", name, onOff(on))
	return ctx.Print(text, map[string]any{"name": name, "remoteControl": on})
}

// settingReopener adds the project's current Remote Control setting to each
// reopen request. It never copies the old session's choice. A request that
// already asks for Remote Control, such as the hub's, keeps it.
type settingReopener struct{ inner lifecycle.Reopener }

func (r settingReopener) Resume(ctx context.Context, req resume.Request) (resume.Result, error) {
	req.RemoteControl = req.RemoteControl || remoteControlFor(req.Repo)
	return r.inner.Resume(ctx, req)
}
