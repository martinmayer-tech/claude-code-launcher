package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

const restoreUsage = "usage: ccl restore [--json]"

func init() {
	Register(Command{
		Name:    "restore",
		Summary: "Finish the open snapshot job and reopen each recorded session once",
		Run:     runRestore,
	})
}

func runRestore(ctx *Context, args []string) error {
	if len(args) > 0 {
		return UsageErrorf("%s", restoreUsage)
	}
	_, _ = fmt.Fprintln(ctx.Stderr, "Reopening any recorded sessions. Each one waits up to 10 seconds to confirm that it stays up.")
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	rep, ended, err := restoreSessions(runCtx)
	if err != nil {
		return err
	}
	text := "No job is waiting."
	if !rep.Idle {
		text = fmt.Sprintf("The job reads %s.", rep.Phase)
		if len(rep.Sessions) > 0 {
			text = sessionLines(rep) + "\n" + text
		}
	}
	failed := false
	if len(ended) > 0 {
		text, failed = endedResult(ended)
		rep.Sessions = ended
	}
	if err := printJob(ctx, text, rep); err != nil {
		return err
	}
	if failed || !rep.Idle && rep.Phase != lifecycle.PhaseDone {
		return ErrReported
	}
	return nil
}
