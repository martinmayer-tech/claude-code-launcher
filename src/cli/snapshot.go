package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const snapshotUsage = "usage: ccl snapshot [--json]"

// newJob is a variable so tests can swap it. snapshot and restore share it.
var newJob = defaultJob

func init() {
	Register(Command{
		Name:    "snapshot",
		Summary: "Record the running sessions except the hub and close them. Run ccl restore to reopen them",
		Run:     runSnapshot,
	})
}

// defaultJob wires the real terminal, registry, closer, and resumer.
func defaultJob() (*lifecycle.Job, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	term := &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")}
	reg := registry.Open(dir, registry.WithWindowLister(sessions.WindowSource(term)))
	return &lifecycle.Job{
		Dir:      dir,
		Registry: reg,
		Closer:   &sessions.Closer{Terminal: term, Registry: reg},
		Reopener: settingReopener{inner: &resume.Resumer{Terminal: term, Registry: reg, Procs: resume.NewProcesses()}},
	}, nil
}

func runSnapshot(ctx *Context, args []string) error {
	if len(args) > 0 {
		return UsageErrorf("%s", snapshotUsage)
	}
	job, err := newJob()
	if err != nil {
		return err
	}
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	rep, err := job.Snapshot(runCtx)
	if err != nil {
		return err
	}
	text := "no running sessions"
	if len(rep.Sessions) > 0 {
		text = sessionLines(rep) + "\nRun ccl restore to reopen them."
	}
	if err := printJob(ctx, text, rep); err != nil {
		return err
	}
	if rep.Count(lifecycle.StateCloseFailed) > 0 {
		return ErrReported
	}
	return nil
}

type jobRow struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Detail string `json:"detail"`
}

func printJob(ctx *Context, text string, rep lifecycle.Report) error {
	rows := make([]jobRow, len(rep.Sessions))
	for i, s := range rep.Sessions {
		rows[i] = jobRow{s.Name, string(s.State), s.Detail}
	}
	return ctx.Print(text, map[string]any{"phase": rep.Phase, "idle": rep.Idle, "sessions": rows})
}

func sessionLines(rep lifecycle.Report) string {
	lines := make([]string, len(rep.Sessions))
	for i, s := range rep.Sessions {
		lines[i] = fmt.Sprintf("%s: %s", s.Name, s.State)
		if s.Detail != "" {
			lines[i] += " (" + s.Detail + ")"
		}
	}
	return strings.Join(lines, "\n")
}
