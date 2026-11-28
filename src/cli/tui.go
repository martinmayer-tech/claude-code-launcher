package cli

import (
	"os"

	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

const tuiUsage = "usage: ccl tui"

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
	if len(args) > 0 || ctx.JSON {
		return UsageErrorf("%s", tuiUsage)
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
	return tui.Run(tuiBackend{}, os.Stdin, ctx.Stdout)
}
