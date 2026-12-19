package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// claudeEverywhere reports a claude process for every entry on every tty.
type claudeEverywhere struct{ dir string }

func (c claudeEverywhere) Commands(string) ([]string, error) {
	entries, err := registry.Open(c.dir).List()
	if err != nil {
		return nil, err
	}
	var cmds []string
	for _, e := range entries {
		cmds = append(cmds, "claude --session-id "+e.SessionID)
	}
	return cmds, nil
}

type listEnv struct {
	term *terminal.Fake
	dir  string
	// externals feeds the live Claude Code sessions. Nil gives none.
	externals registry.ExternalSource
}

// newListEnv points the list command at a fake terminal and a temporary registry.
func newListEnv(t *testing.T) *listEnv {
	t.Helper()
	e := &listEnv{
		term: &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
		dir:  t.TempDir(),
	}
	saved := newLister
	newLister = func() (*registry.Registry, error) {
		return registry.Open(e.dir, registry.WithWindowLister(sessions.WindowSource(e.term)), registry.WithProcessLister(claudeEverywhere{e.dir}), registry.WithExternalSource(e.externals)), nil
	}
	t.Cleanup(func() { newLister = saved })
	return e
}

// add opens a fake window and records an entry for it.
func (e *listEnv) add(t *testing.T, name string, openWindow bool) {
	t.Helper()
	ent := registry.Entry{Name: name, RepoPath: "/work/" + name, SessionID: "id-" + name, Status: registry.StatusRunning}
	if openWindow {
		w, err := e.term.Open(t.Context(), terminal.OpenRequest{Name: name, Dir: t.TempDir(), Command: "claude"})
		if err != nil {
			t.Fatal(err)
		}
		ent.WindowID, ent.TTY = w.ID, w.TTY
	} else {
		ent.TTY = "/dev/ttys900"
	}
	if err := registry.Open(e.dir).Add(ent); err != nil {
		t.Fatal(err)
	}
}

func TestReq001ListShowsStatus(t *testing.T) {
	e := newListEnv(t)
	e.add(t, "api", true)
	e.add(t, "gone", false)
	out, errOut, code := run("list", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Sessions []struct {
			Name      string
			RepoPath  string
			SessionID string
			WindowID  string
			Status    string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	if len(got.Sessions) != 2 || got.Sessions[0].Name != "api" || got.Sessions[0].Status != "running" || got.Sessions[0].SessionID != "id-api" {
		t.Fatalf("sessions %+v", got.Sessions)
	}
	if got.Sessions[1].Name != "gone" || got.Sessions[1].Status != "window-lost" {
		t.Fatalf("second session %+v", got.Sessions[1])
	}
}

func TestReq001ListTextTable(t *testing.T) {
	e := newListEnv(t)
	e.add(t, "api", true)
	out, _, code := run("list")
	if code != 0 || !strings.Contains(out, "NAME") || !strings.Contains(out, "api") || !strings.Contains(out, "running") || strings.Contains(out, "HUB") || !strings.Contains(out, "/work/api") {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq001ListEmptyRegistry(t *testing.T) {
	newListEnv(t)
	out, errOut, code := run("list")
	if code != 0 || errOut != "" || !strings.Contains(out, "no sessions") {
		t.Fatalf("code %d, out %q, stderr %q", code, out, errOut)
	}
	out, _, code = run("list", "--json")
	if code != 0 || strings.TrimSpace(out) != `{"sessions":[]}` {
		t.Fatalf("code %d, json %q", code, out)
	}
}

func TestReq001ListWindowFailureGivesUnknown(t *testing.T) {
	e := newListEnv(t)
	e.add(t, "api", true)
	e.term.ListErr = terminal.ErrPermission
	out, _, code := run("list", "--json")
	if code != 0 || !strings.Contains(out, `"status":"unknown"`) {
		t.Fatalf("code %d, out %q", code, out)
	}
}

func TestReq001ListRejectsArguments(t *testing.T) {
	newListEnv(t)
	for _, args := range [][]string{{"list", "api"}, {"list", "--all"}} {
		if _, _, code := run(args...); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}

func TestReq001ListWiringError(t *testing.T) {
	saved := newLister
	newLister = func() (*registry.Registry, error) { return nil, errors.New("no home") }
	t.Cleanup(func() { newLister = saved })
	if _, errOut, code := run("list"); code != 1 || !strings.Contains(errOut, "no home") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestReq001ListRemovesTheLauncherOfAnEndedSession(t *testing.T) {
	e := newListEnv(t)
	e.add(t, "live", true)
	e.add(t, "ended", true)
	ended := e.term.Windows()[1]
	if err := registry.Open(e.dir).Update("ended", func(en *registry.Entry) { en.TTY = ended.TTY }); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	for _, w := range e.term.Windows() {
		if err := os.Chtimes(w.Launcher, old, old); err != nil {
			t.Fatal(err)
		}
	}
	saved := pruneLaunchers
	pruneLaunchers = func(entries []registry.Entry) {
		_ = sessions.PruneLaunchers(t.Context(), e.term.Dir, e.term, entries, time.Now())
	}
	t.Cleanup(func() { pruneLaunchers = saved })
	// The fake process lister reports claude on every tty, so mark the entry exited by hand.
	reg := registry.Open(e.dir, registry.WithWindowLister(sessions.WindowSource(e.term)), registry.WithProcessLister(exitedOn{ended.TTY, e.dir}), registry.WithExternalSource(nil), registry.WithPIDProber(nil))
	newLister = func() (*registry.Registry, error) { return reg, nil }
	if _, errOut, code := run("list", "--json"); code != 0 {
		t.Fatalf("code %d, %s", code, errOut)
	}
	if _, err := os.Stat(ended.Launcher); !os.IsNotExist(err) {
		t.Fatalf("ended launcher stays: %v", err)
	}
	for _, w := range e.term.Windows() {
		if w.ID != ended.ID {
			if _, err := os.Stat(w.Launcher); err != nil {
				t.Fatalf("running launcher gone: %v", err)
			}
		}
	}
}

// exitedOn reports claude on every tty except one.
type exitedOn struct{ tty, dir string }

func (x exitedOn) Commands(tty string) ([]string, error) {
	if tty == x.tty {
		return []string{"-zsh"}, nil
	}
	return claudeEverywhere{x.dir}.Commands(tty)
}

// liveOnly reports a claude process only for the session ids it holds.
type liveOnly map[string]bool

func (l liveOnly) Commands(string) ([]string, error) {
	var cmds []string
	for id := range l {
		cmds = append(cmds, "claude --session-id "+id)
	}
	return cmds, nil
}

// newPruneEnv seeds two exited entries (8 days and 1 day old) and a running one.
func newPruneEnv(t *testing.T) *listEnv {
	t.Helper()
	e := &listEnv{term: &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")}, dir: t.TempDir()}
	saved, savedPrune := newLister, pruneLaunchers
	pruneLaunchers = func([]registry.Entry) {}
	newLister = func() (*registry.Registry, error) {
		return registry.Open(e.dir, registry.WithWindowLister(sessions.WindowSource(e.term)), registry.WithProcessLister(liveOnly{"id-live": true}), registry.WithSessionStates(nil)), nil
	}
	t.Cleanup(func() { newLister, pruneLaunchers = saved, savedPrune })
	seed := func(name string, age time.Duration, openWindow bool) {
		clock := registry.WithClock(func() time.Time { return time.Now().Add(-age) })
		ent := registry.Entry{Name: name, RepoPath: "/work/" + name, SessionID: "id-" + name, Status: registry.StatusExited, TTY: "/dev/ttys900"}
		if openWindow {
			w, err := e.term.Open(t.Context(), terminal.OpenRequest{Name: name, Dir: t.TempDir(), Command: "claude"})
			if err != nil {
				t.Fatal(err)
			}
			ent.Status, ent.WindowID, ent.TTY = registry.StatusRunning, w.ID, w.TTY
		}
		if err := registry.Open(e.dir, clock).Add(ent); err != nil {
			t.Fatal(err)
		}
	}
	seed("old", 8*24*time.Hour, false)
	seed("recent", 24*time.Hour, false)
	seed("live", 0, true)
	return e
}

func listedNames(t *testing.T, e *listEnv) []string {
	t.Helper()
	list, err := registry.Open(e.dir).List()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, x := range list {
		names = append(names, x.Name)
	}
	return names
}

func TestReq001ListDropsExitedEntriesOlderThanSevenDays(t *testing.T) {
	e := newPruneEnv(t)
	out, _, code := run("list")
	if code != 0 || strings.Contains(out, "old") && strings.Contains(out, "/work/old") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if got := strings.Join(listedNames(t, e), ","); got != "live,recent" {
		t.Fatalf("kept %s", got)
	}
}

func TestReq001ListPruneRemovesEveryExitedEntry(t *testing.T) {
	e := newPruneEnv(t)
	out, _, code := run("list", "--prune")
	if code != 0 || !strings.Contains(out, "pruned old") || !strings.Contains(out, "pruned recent") {
		t.Fatalf("code %d, out %q", code, out)
	}
	if got := strings.Join(listedNames(t, e), ","); got != "live" {
		t.Fatalf("kept %s", got)
	}
}

func TestReq001ListPruneJSONNamesTheRemovedEntries(t *testing.T) {
	newPruneEnv(t)
	out, _, code := run("list", "--json", "--prune")
	var got struct {
		Pruned   []string
		Sessions []struct{ Name string }
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("code %d, out %q, err %v", code, out, err)
	}
	if len(got.Pruned) != 2 || len(got.Sessions) != 1 || got.Sessions[0].Name != "live" {
		t.Fatalf("got %+v", got)
	}
}

func TestReq001ListRejectsAnUnknownFlagAfterPrune(t *testing.T) {
	e := newPruneEnv(t)
	if _, _, code := run("list", "--prune", "--all"); code != 2 {
		t.Fatalf("code %d, want 2", code)
	}
	if len(listedNames(t, e)) != 3 {
		t.Fatal("a usage error removed an entry")
	}
}
