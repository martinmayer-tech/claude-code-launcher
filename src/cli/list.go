package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

const listUsage = "usage: ccl list [--json] [--prune]"

// newLister is a variable so tests can swap it.
var newLister = defaultLister

// listNow is the clock of the wait times. Tests swap it.
var listNow = time.Now

func init() {
	Register(Command{
		Name:    "list",
		Summary: "List the sessions that ccl opened, with their status",
		Run:     runList,
	})
}

// defaultLister wires the registry to the real window list.
func defaultLister() (*registry.Registry, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	term := &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")}
	return registry.Open(dir, registry.WithWindowLister(sessions.WindowSource(term))), nil
}

// pruneLaunchers removes the launchers of ended sessions. Tests swap it. It
// reports no error, because a failed prune must never fail the command.
var pruneLaunchers = defaultPruneLaunchers

func defaultPruneLaunchers(entries []registry.Entry) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "launchers")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = sessions.PruneLaunchers(ctx, dir, &terminal.AppleScript{Dir: dir}, entries, time.Now())
}

type sessionRow struct {
	Name      string          `json:"name"`
	RepoPath  string          `json:"repoPath"`
	SessionID string          `json:"sessionId"`
	WindowID  string          `json:"windowId"`
	Status    registry.Status `json:"status"`
	// RemoteControl is true for a session that started with Remote Control on.
	RemoteControl bool `json:"remoteControl"`
	// EndedAtRestart is true for a session that the last boot ended.
	EndedAtRestart bool `json:"endedAtRestart,omitempty"`
	// External is true for a live Claude Code session that ccl did not open.
	External bool `json:"external,omitempty"`
	// WaitingSince is the start of the wait of a waiting session, to the second.
	WaitingSince time.Time `json:"waitingSince,omitzero"`
}

// waitingSince is the start of the wait for a waiting session, else zero.
func waitingSince(status registry.Status, start time.Time) time.Time {
	if status != registry.StatusWaiting {
		return time.Time{}
	}
	return start
}

// withWait sets the wait start on the row of a waiting session.
func (r sessionRow) withWait(start time.Time) sessionRow {
	r.WaitingSince = waitingSince(r.Status, start).Truncate(time.Second)
	return r
}

// statusText is the text of the status column.
func (r sessionRow) statusText(now time.Time) string {
	if r.Status == registry.StatusExited && r.EndedAtRestart {
		return string(r.Status) + " (restart)"
	}
	if r.Status != registry.StatusWaiting {
		return string(r.Status)
	}
	return tui.WaitText(r.WaitingSince, now)
}

func runList(ctx *Context, args []string) error {
	prune := false
	for _, a := range args {
		if a != "--prune" {
			return UsageErrorf("%s", listUsage)
		}
		prune = true
	}
	reg, err := newLister()
	if err != nil {
		return err
	}
	entries, err := reg.Reconcile()
	if err != nil {
		return err
	}
	limit := sessions.DropAge
	if prune {
		limit = 0
	}
	removed, err := sessions.PruneExited(reg, entries, limit, time.Now())
	if err != nil {
		return err
	}
	entries = without(entries, removed)
	pruneLaunchers(entries)
	rows := make([]sessionRow, len(entries))
	width := len("NAME")
	for i, e := range entries {
		rows[i] = sessionRow{Name: e.Name, RepoPath: e.RepoPath, SessionID: e.SessionID, WindowID: e.WindowID, Status: e.Status, RemoteControl: e.RemoteControl, EndedAtRestart: e.EndedAtRestart}.withWait(e.UpdatedAt)
		width = max(width, len(e.Name))
	}
	for _, x := range externalSessions(reg) {
		row := sessionRow{Name: externalName(x.PID), RepoPath: x.CWD, SessionID: x.SessionID, Status: x.Status, External: true}
		rows = append(rows, row.withWait(x.StatusUpdatedAt))
		width = max(width, len(externalName(x.PID)))
	}
	text := "no sessions"
	if len(rows) > 0 {
		now := listNow()
		statusWidth := 11
		for _, r := range rows {
			statusWidth = max(statusWidth, len(r.statusText(now)))
		}
		lines := []string{fmt.Sprintf("%-*s  %-*s  %-3s  %s", width, "NAME", statusWidth, "STATUS", "RC", "REPO")}
		for _, r := range rows {
			rc := ""
			if r.RemoteControl {
				rc = "on"
			}
			line := fmt.Sprintf("%-*s  %-*s  %-3s  %s", width, r.Name, statusWidth, r.statusText(now), rc, r.RepoPath)
			if r.External {
				line += "  external"
			}
			lines = append(lines, line)
		}
		text = strings.Join(lines, "\n")
	}
	out := map[string]any{"sessions": rows}
	if prune {
		out["pruned"] = append([]string{}, removed...)
		for i := len(removed) - 1; i >= 0; i-- {
			text = "pruned " + removed[i] + "\n" + text
		}
	}
	return ctx.Print(text, out)
}

// without returns the entries whose names are not in removed.
func without(entries []registry.Entry, removed []string) []registry.Entry {
	if len(removed) == 0 {
		return entries
	}
	gone := make(map[string]bool, len(removed))
	for _, n := range removed {
		gone[n] = true
	}
	var kept []registry.Entry
	for _, e := range entries {
		if !gone[e.Name] {
			kept = append(kept, e)
		}
	}
	return kept
}
