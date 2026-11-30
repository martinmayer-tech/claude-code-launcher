package cli

import (
	"os"

	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

const tuiUsage = "usage: ccl tui [--no-motion]"

// startTUI and stdoutIsTerminal are variables so tests can swap them.
var (
	startTUI         = defaultStartTUI
	stdoutIsTerminal = isTerminal
)

func init() {
	Register(Command{
		Name:    "tui",
		Summary: "Open the terminal screen that lists projects and sessions and controls them",
		Run:     runTUI,
	})
}

// isTerminal reports whether w is a terminal. Only a character device counts.
func isTerminal(w any) bool {
	f, ok := w.(*os.File)
	if !ok || f == nil {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func runTUI(ctx *Context, args []string) error {
	if ctx.JSON {
		return UsageErrorf("%s", tuiUsage)
	}
	for _, a := range args {
		if a != "--no-motion" {
			return UsageErrorf("%s", tuiUsage)
		}
		ctx.NoMotion = true
	}
	if !stdoutIsTerminal(ctx.Stdout) {
		return errNoTerminal
	}
	return startTUI(ctx)
}

// defaultStartTUI runs the TUI on the real standard input and output.
func defaultStartTUI(ctx *Context) error {
	if !isTerminal(os.Stdin) {
		return errNoTerminal
	}
	return tui.Run(tuiBackend{}, os.Stdin, ctx.Stdout, motionOn(ctx), Version)
}

// motionOn reports whether the characters animate. The flag wins over the
// setting, and a store that can't be read leaves motion on.
func motionOn(ctx *Context) bool {
	if ctx.NoMotion {
		return false
	}
	store, err := projectStore()
	return err != nil || store.Motion()
}
