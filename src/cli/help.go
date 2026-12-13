package cli

import (
	"fmt"
	"strings"
)

// HelpFlag describes one flag on a help page.
type HelpFlag struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Help is the page that a command prints for -h, --help, or ccl help.
type Help struct {
	Usage       []string   `json:"usage"`
	Description string     `json:"description"`
	Flags       []HelpFlag `json:"flags"`
	Changes     string     `json:"changes"`
	Examples    []string   `json:"examples"`
	// Subs holds the pages of subcommands, as ccl project add has.
	Subs map[string]Help `json:"-"`
}

var jsonFlag = HelpFlag{"--json", "Print the result as one JSON object."}

// helpPages holds one page for each registered command, hidden ones included.
var helpPages = map[string]Help{
	"close": {
		Usage:       []string{"ccl close [--json] {name}", "ccl close [--json] --all"},
		Description: "Closes one session by name, or every session that has not exited.",
		Flags:       []HelpFlag{{"--all", "Close every session that has not exited."}, jsonFlag},
		Changes:     "Closes the Terminal window of each session and stops its Claude Code process. It refuses a session that ccl did not open. The registry keeps each session id, so ccl resume can reopen the session.",
		Examples:    []string{"ccl close docs", "ccl close --all"},
	},
	"doctor": {
		Usage:       []string{"ccl doctor [--json]"},
		Description: "Checks that this machine can run ccl and prints one line for each check with a fix.",
		Flags:       []HelpFlag{jsonFlag},
		Changes:     "Changes nothing and opens no window. Exit 1 means a check failed. A warning exits 0.",
		Examples:    []string{"ccl doctor"},
	},
	"group": {
		Usage: []string{
			"ccl group add {group} {project}...",
			"ccl group list [--json]",
			"ccl group remove {group}",
		},
		Description: "Adds, lists, or removes a group: a named list of projects. Run ccl group {subcommand} --help for one page each.",
		Changes:     "Writes or deletes a group. It opens no window. ccl open --group opens the sessions.",
		Examples:    []string{"ccl group add work api web", "ccl group list"},
		Subs: map[string]Help{
			"add": {
				Usage:       []string{"ccl group add {group} {project}..."},
				Description: "Saves a group of projects in the order you give them. It refuses a taken group name and an unknown project, names each one, and then saves nothing.",
				Changes:     "Saves the group. It opens no window.",
				Examples:    []string{"ccl group add work api web"},
			},
			"list": {
				Usage:       []string{"ccl group list [--json]"},
				Description: "Lists each group with its projects.",
				Flags:       []HelpFlag{jsonFlag},
				Changes:     "Changes nothing and opens no window.",
				Examples:    []string{"ccl group list"},
			},
			"remove": {
				Usage:       []string{"ccl group remove {group}"},
				Description: "Removes a group.",
				Changes:     "Deletes the group. It leaves the projects and any open window as they are.",
				Examples:    []string{"ccl group remove work"},
			},
		},
	},
	"install": {
		Usage:       []string{"ccl install [--no-probe] [--json]"},
		Description: "Places a signed ccl at ~/.local/bin/ccl, removes an old hub install, and tests the Terminal Automation grant.",
		Flags:       []HelpFlag{{"--no-probe", "Skip the probes."}, jsonFlag},
		Changes:     "Writes the ccl binary and removes the files of an old hub install. The probes list the Terminal windows and open none.",
		Examples:    []string{"ccl install", "ccl install --no-probe"},
	},
	"job-run": {
		Usage:       []string{"ccl job-run update|restart {id}"},
		Description: "Runs an update or restart job. A launchd plist calls this command, so nobody runs it by hand.",
		Changes:     "Closes the window of every session, upgrades Claude Code for update, and reopens each session in a new window.",
		Examples:    []string{"ccl job-run update 0123456789abcdef"},
	},
	"list": {
		Usage:       []string{"ccl list [--json] [--prune]"},
		Description: "Lists the sessions that ccl opened, and the live Claude Code sessions in a project folder that ccl did not open, with their status. A waiting session shows how long it has waited, and --json gives the start as waitingSince.",
		Flags:       []HelpFlag{{"--prune", "Remove every exited session from the list and print each name."}, jsonFlag},
		Changes:     "Changes no window. It removes the launcher scripts of ended sessions and each exited session that is more than 7 days old. With --prune, it removes every exited session. It never removes a session of another status. A session that ccl did not open shows as external, and ccl never changes it.",
		Examples:    []string{"ccl list", "ccl list --prune", "ccl list --json"},
	},
	"motion": {
		Usage:       []string{"ccl motion [on|off]"},
		Description: "Shows or sets whether the TUI characters animate.",
		Changes:     "With on or off, it writes the motion setting. With no argument, it changes nothing. It opens no window.",
		Examples:    []string{"ccl motion", "ccl motion off"},
	},
	"notify": {
		Usage:       []string{"ccl notify [on|off]"},
		Description: "Shows or sets whether the TUI sends a macOS notification when a session starts to wait.",
		Changes:     "With on or off, it writes the notify setting. With no argument, it changes nothing. It opens no window.",
		Examples:    []string{"ccl notify", "ccl notify off"},
	},
	"open": {
		Usage:       []string{"ccl open {project} [--name {name}] [--json]", "ccl open --group {group} [--json]"},
		Description: "Opens a Claude Code session in the folder of a project, or one in each project of a group.",
		Flags:       []HelpFlag{{"--name {name}", "Name the session. The default is the project name."}, {"--group {group}", "Open one session in each project of the group, in order. It takes no project and no --name."}, jsonFlag},
		Changes:     "Opens a new Terminal window for each session and starts Claude Code in it. It adds each session to the registry. It turns Remote Control on only when the project setting is on. With --group, a failed open does not stop the rest, and the command exits 1.",
		Examples:    []string{"ccl open myproject", "ccl open myproject --name docs", "ccl open --group work"},
	},
	"probe": {
		Usage:       []string{"ccl probe terminal --out {file}"},
		Description: "Probes the Terminal Automation grant. The install command calls this command, so nobody runs it by hand.",
		Flags:       []HelpFlag{{"--out {file}", "Write the result to this file."}},
		Changes:     "Lists the Terminal windows and opens none. It writes the result to the file.",
		Examples:    []string{"ccl probe terminal --out probe.json"},
	},
	"project": {
		Usage: []string{
			"ccl project add {path} [--name {name}] [--json]",
			"ccl project list [--json]",
			"ccl project rename {old} {new} [--json]",
			"ccl project remove {name}",
			"ccl project set {name} remote-control on|off",
			"ccl project root [path] [--json]",
		},
		Description: "Adds, lists, renames, removes, or sets up a project: a local folder that Claude Code trusts. Run ccl project {subcommand} --help for one page each.",
		Changes:     "Only project add can open a window, and only after you answer yes to the trust question. ccl open starts a session.",
		Examples:    []string{"ccl project add ~/code/demo", "ccl project list"},
		Subs: map[string]Help{
			"add": {
				Usage:       []string{"ccl project add {path} [--name {name}] [--json]"},
				Description: "Checks that Claude Code trusts the folder and saves it as a project. If it does not, ccl asks whether to open Claude Code there, waits up to 2 minutes for you to accept the prompt, and then adds the project. Run ccl open {name} to start a session.",
				Flags:       []HelpFlag{{"--name {name}", "Name the project. Below the projects folder, the default joins the relative path with hyphens. Elsewhere it is the folder name. See ccl project root."}, jsonFlag},
				Changes:     "Saves the project. It opens no window unless the folder is untrusted and you answer yes to the question. With --json or with no terminal, it never asks.",
				Examples:    []string{"ccl project add ~/code/demo", "ccl project add . --name demo"},
			},
			"root": {
				Usage:       []string{"ccl project root [path] [--json]"},
				Description: "Prints the projects folder, which is ~/d until you set another. With a path, it saves that folder first. Default project names start below it.",
				Flags:       []HelpFlag{jsonFlag},
				Changes:     "With a path, saves the projects folder. It renames no project and opens no window.",
				Examples:    []string{"ccl project root", "ccl project root ~/code"},
			},
			"list": {
				Usage:       []string{"ccl project list [--json]"},
				Description: "Lists each project with its git branch, folder, and Remote Control setting. A * after the branch marks uncommitted changes to tracked files.",
				Flags:       []HelpFlag{jsonFlag},
				Changes:     "Changes nothing and opens no window.",
				Examples:    []string{"ccl project list"},
			},
			"rename": {
				Usage:       []string{"ccl project rename {old} {new} [--json]"},
				Description: "Renames a project. The folder, the Remote Control setting, and the sessions stay as they are.",
				Flags:       []HelpFlag{jsonFlag},
				Changes:     "Renames the project entry. It opens no window and changes no session.",
				Examples:    []string{"ccl project rename demo docs"},
			},
			"remove": {
				Usage:       []string{"ccl project remove {name}"},
				Description: "Removes a project from the list.",
				Changes:     "Deletes the project entry. It leaves the folder and any open window as they are.",
				Examples:    []string{"ccl project remove demo"},
			},
			"set": {
				Usage:       []string{"ccl project set {name} remote-control on|off"},
				Description: "Turns Remote Control on or off for a project.",
				Changes:     "Writes the project setting. It opens no window. The next open or resume uses the setting.",
				Examples:    []string{"ccl project set demo remote-control on"},
			},
		},
	},
	"restart": {
		Usage:       []string{"ccl restart [--json]"},
		Description: "Closes every session and reopens each one in a launchd job, with no upgrade.",
		Flags:       []HelpFlag{jsonFlag},
		Changes:     "Closes the Terminal window of every session, then opens a new window for each one. The job runs in launchd, so the command returns at once.",
		Examples:    []string{"ccl restart"},
	},
	"restore": {
		Usage:       []string{"ccl restore [--json]"},
		Description: "Finishes the open snapshot job and reopens each recorded session once. With no job open, it reopens the sessions that a restart ended.",
		Flags:       []HelpFlag{jsonFlag},
		Changes:     "Closes any window still pending, then opens a new Terminal window for each recorded session. With no job open, it opens a new window for each session that a restart ended. If there is no such session, it changes nothing.",
		Examples:    []string{"ccl restore"},
	},
	"resume": {
		Usage:       []string{"ccl resume {project} [{id}] [--name {name}] [--json]"},
		Description: "Lists the past sessions of a project, or resumes one.",
		Flags:       []HelpFlag{{"--name {name}", "Name the resumed session."}, jsonFlag},
		Changes:     "With no id, it changes nothing. With an id, it opens a new Terminal window and resumes that session in it.",
		Examples:    []string{"ccl resume myproject", "ccl resume myproject 0b1c2d3e"},
	},
	"snapshot": {
		Usage:       []string{"ccl snapshot [--json]"},
		Description: "Records the running sessions and closes them. Run ccl restore to reopen them.",
		Flags:       []HelpFlag{jsonFlag},
		Changes:     "Closes the Terminal window of every running session. Exit 1 means a close failed.",
		Examples:    []string{"ccl snapshot"},
	},
	"tui": {
		Usage:       []string{"ccl tui [--no-motion]"},
		Description: "Opens the terminal screen that lists projects and sessions and controls them.",
		Flags:       []HelpFlag{{"--no-motion", "Show static faces and start no animation timer."}},
		Changes:     "The screen can open and close windows through its keys. It needs a terminal on standard input and output.",
		Examples:    []string{"ccl tui", "ccl tui --no-motion"},
	},
	"uninstall": {
		Usage:       []string{"ccl uninstall [--keep-data] [--json]"},
		Description: "Removes ccl, any old hub job, and the data folder.",
		Flags:       []HelpFlag{{"--keep-data", "Leave the data folder."}, jsonFlag},
		Changes:     "Deletes the binary and, unless --keep-data is set, the project list and the session registry. It closes no window, so open sessions keep their windows.",
		Examples:    []string{"ccl uninstall", "ccl uninstall --keep-data"},
	},
	"update": {
		Usage:       []string{"ccl update [--json]"},
		Description: "Closes every session, upgrades Claude Code with Homebrew, and reopens the sessions in a launchd job.",
		Flags:       []HelpFlag{jsonFlag},
		Changes:     "Closes the Terminal window of every session, upgrades Claude Code, then opens a new window for each session. The job runs in launchd, so the command returns at once.",
		Examples:    []string{"ccl update"},
	},
}

// helpRequested reports whether any argument is a help flag.
func helpRequested(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}

// findPage returns the page for a command and an optional subcommand. With
// strict set, an unknown subcommand is an error. Otherwise the command page
// answers for it.
func findPage(name string, rest []string, strict bool) (string, Help, error) {
	h, ok := helpPages[name]
	if !ok {
		return "", Help{}, UsageErrorf("no help for %q", name)
	}
	if len(rest) > 0 && len(h.Subs) > 0 {
		if sub, ok := h.Subs[rest[0]]; ok {
			return name + " " + rest[0], sub, nil
		}
		if strict {
			return "", Help{}, UsageErrorf("unknown help topic %q", name+" "+rest[0])
		}
	}
	return name, h, nil
}

// printPage prints the page of a command to stdout.
func printPage(ctx *Context, name string, rest []string, strict bool) error {
	full, h, err := findPage(name, rest, strict)
	if err != nil {
		return err
	}
	return ctx.Print(h.text(), h.object(full))
}

func (h Help) object(name string) map[string]any {
	flags := h.Flags
	if flags == nil {
		flags = []HelpFlag{}
	}
	return map[string]any{
		"name": name, "usage": h.Usage, "description": h.Description,
		"flags": flags, "changes": h.Changes, "examples": h.Examples,
	}
}

func (h Help) text() string {
	var b strings.Builder
	b.WriteString("Usage:\n")
	for _, u := range h.Usage {
		b.WriteString("  " + u + "\n")
	}
	b.WriteString("\n" + h.Description + "\n")
	if len(h.Flags) > 0 {
		b.WriteString("\nFlags:\n")
		for _, f := range h.Flags {
			fmt.Fprintf(&b, "  %-16s %s\n", f.Name, f.Text)
		}
	}
	b.WriteString("\nWhat it changes:\n  " + h.Changes + "\n")
	b.WriteString("\nExamples:\n")
	for _, e := range h.Examples {
		b.WriteString("  " + e + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
