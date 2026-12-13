package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const closeUsage = "usage: ccl close [--json] {name} | --all"

// newCloser is a variable so tests can swap it.
var newCloser = defaultCloser

func init() {
	Register(Command{
		Name:    "close",
		Summary: "Close one session by name, or every session with --all",
		Run:     runClose,
	})
}

// defaultCloser wires the real terminal, registry, process list, and clock.
func defaultCloser() (*sessions.Closer, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &sessions.Closer{
		Terminal: &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")},
		Registry: registry.Open(dir),
	}, nil
}

// parseCloseArgs returns the name, or all when --all is set.
func parseCloseArgs(args []string) (name string, all bool, err error) {
	var pos []string
	for _, a := range args {
		switch {
		case a == "--all":
			all = true
		case strings.HasPrefix(a, "-"):
			return "", false, UsageErrorf("unknown flag %q. %s", a, closeUsage)
		default:
			pos = append(pos, a)
		}
	}
	if all == (len(pos) > 0) || len(pos) > 1 {
		return "", false, UsageErrorf("%s", closeUsage)
	}
	if len(pos) == 1 {
		name = pos[0]
	}
	return name, all, nil
}

func runClose(ctx *Context, args []string) error {
	name, all, err := parseCloseArgs(args)
	if err != nil {
		return err
	}
	c, err := newCloser()
	if err != nil {
		return err
	}
	if all {
		defer pruneAfterClose(c)
		return closeAll(ctx, c)
	}
	res, err := c.Close(context.Background(), name)
	if errors.Is(err, registry.ErrNotFound) && isExternalName(name) {
		return fmt.Errorf("%s is a session ccl did not open. ccl cannot close it", name)
	}
	if err != nil {
		return err
	}
	if err := clearRestartFlag(c, res.Name); err != nil {
		return err
	}
	pruneAfterClose(c)
	return ctx.Print(closedText(res), map[string]any{
		"name":      res.Name,
		"sessionId": res.SessionID,
		"method":    res.Method,
	})
}

// clearRestartFlag drops the restart flag of a session that the human closed,
// so a later restore does not reopen it.
func clearRestartFlag(c *sessions.Closer, name string) error {
	return c.Registry.Update(name, func(e *registry.Entry) { e.EndedAtRestart = false })
}

// pruneAfterClose removes the launchers of ended sessions once a close ends.
func pruneAfterClose(c *sessions.Closer) {
	if entries, err := c.Registry.List(); err == nil {
		pruneLaunchers(entries)
	}
}

func closedText(res sessions.CloseResult) string {
	return fmt.Sprintf("Closed session %s (%s). The entry keeps session id %s for resume.", res.Name, res.Method, res.SessionID)
}

type closeRow struct {
	Name    string `json:"name"`
	Ok      bool   `json:"ok"`
	Skipped string `json:"skipped,omitempty"`
	Method  string `json:"method,omitempty"`
	Error   string `json:"error,omitempty"`
}

func closeAll(ctx *Context, c *sessions.Closer) error {
	results, err := c.CloseAll(context.Background())
	if err != nil {
		return err
	}
	rows := make([]closeRow, len(results))
	lines := make([]string, len(results))
	for i, r := range results {
		row := closeRow{Name: r.Name}
		switch {
		case r.Skipped != "":
			row.Skipped = r.Skipped
			lines[i] = fmt.Sprintf("Skipped %s (%s)", r.Name, r.Skipped)
		case r.Err != nil:
			row.Error = r.Err.Error()
			lines[i] = fmt.Sprintf("Failed %s: %s", r.Name, r.Err)
		default:
			row.Ok, row.Method = true, r.Result.Method
			lines[i] = closedText(r.Result)
		}
		rows[i] = row
	}
	text := "no sessions"
	if len(lines) > 0 {
		text = strings.Join(lines, "\n")
	}
	if err := ctx.Print(text, map[string]any{"results": rows}); err != nil {
		return err
	}
	if sessions.AnyFailed(results) {
		return ErrReported
	}
	return nil
}
