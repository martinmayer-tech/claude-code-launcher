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
)

const (
	projectUsage       = "usage: ccl project add {path} [--name {name}] | list | rename {old} {new} | remove {name} | set {name} remote-control on|off | root [path]"
	projectAddUsage    = "usage: ccl project add {path} [--name {name}]"
	projectListUsage   = "usage: ccl project list [--json]"
	projectRenameUsage = "usage: ccl project rename {old} {new}"
	projectRemoveUsage = "usage: ccl project remove {name}"
	projectSetUsage    = "usage: ccl project set {name} remote-control on|off"
	projectRootUsage   = "usage: ccl project root [path]"
)

// projectHome and projectDataDir are variables so tests can replace them.
var (
	projectHome    = os.UserHomeDir
	projectDataDir = registry.DefaultDir
)

func init() {
	Register(Command{
		Name:    "project",
		Summary: "Add, list, rename, remove, or set up a project. Adding one opens no window unless you accept the trust offer",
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
		return printPage(ctx, "project", nil, false)
	}
	switch args[0] {
	case "add":
		return runProjectAdd(ctx, args[1:])
	case "list":
		return runProjectList(ctx, args[1:])
	case "rename":
		return runProjectRename(ctx, args[1:])
	case "remove":
		return runProjectRemove(ctx, args[1:])
	case "set":
		return runProjectSet(ctx, args[1:])
	case "root":
		return runProjectRoot(ctx, args[1:])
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

// absPath expands a leading ~ and makes the path absolute.
func absPath(arg, home string) (string, error) {
	switch {
	case arg == "~":
		arg = home
	case strings.HasPrefix(arg, "~/"):
		arg = filepath.Join(home, arg[2:])
	}
	return filepath.Abs(arg)
}

// projectFolder turns the path argument into an absolute folder that exists.
func projectFolder(arg, home string) (string, error) {
	abs, err := absPath(arg, home)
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

// defaultProjectName is the name a project at folder takes when the user
// passes none. It depends on the projects folder.
func defaultProjectName(folder, home string) (string, error) {
	store, err := projectStore()
	if err != nil {
		return "", err
	}
	root, err := store.Root(home)
	if err != nil {
		return "", err
	}
	return projects.DefaultName(root, folder), nil
}

// resolveAdd turns the arguments of an add into a valid name and an existing
// folder. It reads the project store and the home folder only.
func resolveAdd(arg, name string) (home, resolved, folder string, err error) {
	home, err = projectHome()
	if err != nil {
		return "", "", "", err
	}
	folder, err = projectFolder(arg, home)
	if err != nil {
		return "", "", "", err
	}
	if name == "" {
		if name, err = defaultProjectName(folder, home); err != nil {
			return "", "", "", err
		}
	}
	if !projects.ValidName(name) {
		return "", "", "", fmt.Errorf("%w %q, use letters, digits, dot, underscore, or hyphen", projects.ErrInvalidName, name)
	}
	return home, name, folder, nil
}

// saveProject stores the project and returns its name and folder.
func saveProject(name, folder string) (string, string, error) {
	store, err := projectStore()
	if err != nil {
		return "", "", err
	}
	if err := store.Add(name, folder); err != nil {
		return "", "", err
	}
	return name, folder, nil
}

// addProject turns a folder argument into a trusted project and saves it. An
// empty name means the default name of the folder. It opens no window. It returns the name
// and the folder that it saved.
func addProject(arg, name string) (string, string, error) {
	home, name, folder, err := resolveAdd(arg, name)
	if err != nil {
		return "", "", err
	}
	if err := projects.CheckTrusted(projects.ClaudeJSONPath(home), folder); err != nil {
		return "", "", err
	}
	return saveProject(name, folder)
}

// addedText is the success line of a project add.
func addedText(name, folder string) string {
	return fmt.Sprintf("Added project %s (%s). Run 'ccl open %s' to start a session.", name, folder, name)
}

func runProjectAdd(ctx *Context, args []string) error {
	arg, name, err := parseProjectAddArgs(args)
	if err != nil {
		return err
	}
	name, folder, err := addProjectOffering(ctx, arg, name)
	if errors.Is(err, projects.ErrInvalidName) {
		return UsageErrorf("%s. Pass --name to choose another. %s", err.Error(), projectAddUsage)
	}
	if err != nil {
		return err
	}
	return ctx.Print(addedText(name, folder), map[string]any{
		"name": name,
		"path": folder,
	})
}

// runProjectRoot prints the projects folder, or saves a new one first.
func runProjectRoot(ctx *Context, args []string) error {
	if len(args) > 1 || (len(args) == 1 && (args[0] == "" || strings.HasPrefix(args[0], "-"))) {
		return UsageErrorf("%s", projectRootUsage)
	}
	home, err := projectHome()
	if err != nil {
		return err
	}
	store, err := projectStore()
	if err != nil {
		return err
	}
	if len(args) == 1 {
		folder, err := projectFolder(args[0], home)
		if err != nil {
			return err
		}
		if err := store.SetRoot(folder); err != nil {
			return err
		}
	}
	root, err := store.Root(home)
	if err != nil {
		return err
	}
	return ctx.Print(root, map[string]string{"root": root})
}

// renameProject renames a project in place and returns the result line.
func renameProject(oldName, newName string) (string, error) {
	store, err := projectStore()
	if err != nil {
		return "", err
	}
	if err := store.Rename(oldName, newName); err != nil {
		return "", err
	}
	return fmt.Sprintf("Renamed project %s to %s.", oldName, newName), nil
}

func runProjectRename(ctx *Context, args []string) error {
	if len(args) != 2 {
		return UsageErrorf("%s", projectRenameUsage)
	}
	text, err := renameProject(args[0], args[1])
	switch {
	case errors.Is(err, projects.ErrInvalidName):
		return UsageErrorf("%s", err.Error())
	case errors.Is(err, projects.ErrNotFound):
		return fmt.Errorf("%w. Run ccl project list", err)
	case err != nil:
		return err
	}
	return ctx.Print(text, map[string]any{"renamed": args[0], "name": args[1]})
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
	rows := projectRows(list)
	return ctx.Print(projectTable(rows), map[string]any{"projects": rows})
}

// projectRow is one project of the list with its git state.
type projectRow struct {
	projects.Project
	// Branch is empty for a folder with no branch.
	Branch string `json:"branch"`
	Dirty  bool   `json:"dirty"`
}

// projectRows reads the git state of each project folder.
func projectRows(list []projects.Project) []projectRow {
	paths := make([]string, len(list))
	for i, p := range list {
		paths[i] = p.Path
	}
	states := tuiBackend{}.GitStates(paths)
	rows := make([]projectRow, len(list))
	for i, p := range list {
		s := states[p.Path]
		rows[i] = projectRow{Project: p, Branch: s.Branch, Dirty: s.Dirty}
	}
	return rows
}

// projectTable draws the text list. A star after the branch marks a dirty one.
func projectTable(rows []projectRow) string {
	if len(rows) == 0 {
		return "no projects. Run ccl project add {path}."
	}
	nameWidth, branchWidth := len("NAME"), len("BRANCH")
	marks := make([]string, len(rows))
	for i, r := range rows {
		marks[i] = r.Branch
		if r.Dirty {
			marks[i] += "*"
		}
		nameWidth = max(nameWidth, len(r.Name))
		branchWidth = max(branchWidth, len(marks[i]))
	}
	lines := []string{fmt.Sprintf("%-*s  %-*s  %s", nameWidth, "NAME", branchWidth, "BRANCH", "PATH")}
	for i, r := range rows {
		lines = append(lines, fmt.Sprintf("%-*s  %-*s  %s  remote-control %s",
			nameWidth, r.Name, branchWidth, marks[i], r.Path, onOff(r.RemoteControl)))
	}
	return strings.Join(lines, "\n")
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
// already asks for Remote Control keeps it.
type settingReopener struct{ inner lifecycle.Reopener }

func (r settingReopener) Resume(ctx context.Context, req resume.Request) (resume.Result, error) {
	req.RemoteControl = req.RemoteControl || remoteControlFor(req.Repo)
	return r.inner.Resume(ctx, req)
}
