// Package cli holds the ccl command registry, the output helpers, and the
// dispatch from arguments to a command.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
)

// Version is the release version. The build sets it with
// -ldflags "-X github.com/martinmayer-tech/claude-code-launcher/src/cli.Version=x.y.z".
var Version = "dev"

// ErrReported tells Run that the command already printed its failure.
// Run then exits 1 and prints nothing more.
var ErrReported = errors.New("reported")

// Context carries the global flags and the output streams to a command.
type Context struct {
	JSON bool
	// NoMotion is true when the human passed --no-motion to start the TUI.
	NoMotion bool
	Stdout   io.Writer
	Stderr   io.Writer
}

// Print writes human text, or v as one JSON object when --json is set.
func (c *Context) Print(human string, v any) error {
	if c.JSON {
		return json.NewEncoder(c.Stdout).Encode(v)
	}
	_, err := fmt.Fprintln(c.Stdout, human)
	return err
}

// Command is one ccl subcommand. A command file registers it from init.
type Command struct {
	Name    string
	Summary string
	Run     func(ctx *Context, args []string) error
	// Hidden keeps the command out of the help. A launchd job calls it.
	Hidden bool
}

var commands = map[string]Command{}

// Register adds a command. It panics on an empty or duplicate name.
func Register(c Command) {
	if c.Name == "" {
		panic("cli: command with an empty name")
	}
	if _, dup := commands[c.Name]; dup {
		panic("cli: duplicate command " + c.Name)
	}
	commands[c.Name] = c
}

// UsageError marks a mistake in how the user called ccl. Run exits 2 for it.
type UsageError struct{ Msg string }

func (e *UsageError) Error() string { return e.Msg }

// UsageErrorf builds a UsageError from a format string.
func UsageErrorf(format string, a ...any) error {
	return &UsageError{Msg: fmt.Sprintf(format, a...)}
}

// Run parses args, runs the matching command, and returns the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	ctx := &Context{Stdout: stdout, Stderr: stderr}
	rest := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--json" {
			ctx.JSON = true
			continue
		}
		rest = append(rest, a)
	}
	if len(rest) == 1 && rest[0] == "--no-motion" {
		ctx.NoMotion = true
		rest = rest[:0]
	}
	if len(rest) == 0 {
		if !ctx.JSON && stdoutIsTerminal(stdout) {
			return finish(ctx, startTUI(ctx))
		}
		return finish(ctx, printHelp(ctx))
	}
	switch rest[0] {
	case "--version":
		return finish(ctx, ctx.Print("ccl "+Version, map[string]string{"version": Version}))
	case "--help", "-h", "help":
		return finish(ctx, printHelp(ctx))
	}
	cmd, ok := commands[rest[0]]
	if !ok {
		return finish(ctx, UsageErrorf("unknown command %q. Run ccl --help.", rest[0]))
	}
	return finish(ctx, cmd.Run(ctx, rest[1:]))
}

// finish turns a command result into an exit code and prints the error.
func finish(ctx *Context, err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, ErrReported) {
		return 1
	}
	if ctx.JSON {
		_ = json.NewEncoder(ctx.Stderr).Encode(map[string]string{"error": err.Error()})
	} else {
		_, _ = fmt.Fprintln(ctx.Stderr, "ccl: "+err.Error())
	}
	var usage *UsageError
	if errors.As(err, &usage) {
		return 2
	}
	return 1
}

type commandInfo struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

func printHelp(ctx *Context) error {
	names := make([]string, 0, len(commands))
	for n, c := range commands {
		if !c.Hidden {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	infos := make([]commandInfo, 0, len(names))
	text := "Usage: ccl [--json] <command> [args]\n\nCommands:"
	for _, n := range names {
		infos = append(infos, commandInfo{n, commands[n].Summary})
		text += fmt.Sprintf("\n  %-12s %s", n, commands[n].Summary)
	}
	return ctx.Print(text, map[string]any{"commands": infos})
}
