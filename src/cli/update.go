package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

const (
	updateUsage  = "usage: ccl update [--json]"
	restartUsage = "usage: ccl restart [--json]"
	jobRunUsage  = "usage: ccl job-run update|restart {id}"
	// jobPath is the PATH of the launchd job. launchd gives a job almost none.
	jobPath = "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
)

// The next three variables let tests swap the real launchd and process calls.
var (
	newLauncher                    = defaultLauncher
	newUpdater                     = defaultUpdater
	bootoutRunner lifecycle.Runner = lifecycle.ExecRunner{}
	currentUID                     = os.Getuid
)

func init() {
	Register(Command{
		Name:    "update",
		Summary: "Close every session, upgrade Claude Code with Homebrew, and reopen them in a launchd job",
		Run:     func(ctx *Context, args []string) error { return runStart(ctx, args, lifecycle.KindUpdate, updateUsage) },
	})
	Register(Command{
		Name:    "restart",
		Summary: "Close every session and reopen them in a launchd job, with no upgrade",
		Run: func(ctx *Context, args []string) error {
			return runStart(ctx, args, lifecycle.KindRestart, restartUsage)
		},
	})
	Register(Command{Name: "job-run", Summary: "Run an update or restart job under launchd", Hidden: true, Run: runJob})
}

func defaultLauncher() (*lifecycle.Launcher, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return &lifecycle.Launcher{Dir: dir, Exe: exe, UID: currentUID(), Home: home, Path: jobPath, Runner: lifecycle.ExecRunner{}}, nil
}

func defaultUpdater(log io.Writer) (*lifecycle.Updater, error) {
	job, err := newJob()
	if err != nil {
		return nil, err
	}
	return &lifecycle.Updater{Job: job, Runner: lifecycle.ExecRunner{}, Log: log}, nil
}

func runStart(ctx *Context, args []string, kind lifecycle.Kind, usage string) error {
	if len(args) > 0 {
		return UsageErrorf("%s", usage)
	}
	l, err := newLauncher()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	id, err := l.Start(runCtx, kind)
	if err != nil {
		return err
	}
	text := fmt.Sprintf("Started %s job %s. The job closes every session and reopens them. Status: %s", kind, id, filepath.Join(l.Dir, "update.json"))
	return ctx.Print(text, map[string]string{"id": id, "kind": string(kind)})
}

func runJob(ctx *Context, args []string) error {
	if len(args) != 2 || !lifecycle.ValidID(args[1]) || (args[0] != string(lifecycle.KindUpdate) && args[0] != string(lifecycle.KindRestart)) {
		return UsageErrorf("%s", jobRunUsage)
	}
	kind, id := lifecycle.Kind(args[0]), args[1]
	u, err := newUpdater(ctx.Stdout)
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	_, runErr := u.Run(runCtx, kind, id)
	// The final status is on disk, so the job can leave launchd.
	lifecycle.Bootout(context.Background(), bootoutRunner, currentUID(), id)
	return runErr
}
