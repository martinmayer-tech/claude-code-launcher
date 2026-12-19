package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// REQ-001 (feature 0000121-reopen-sessions-after-a-restart): ccl list shows
// the sessions that a restart ended.

// restartNoWindows reports no Terminal window.
type restartNoWindows struct{}

func (restartNoWindows) Windows() ([]registry.Window, error) { return nil, nil }

// restartNoProcs reports no process on any tty.
type restartNoProcs struct{}

func (restartNoProcs) Commands(string) ([]string, error) { return nil, nil }

// restartBootAt reports a fixed boot time.
type restartBootAt struct{ at time.Time }

func (b restartBootAt) BootTime() (time.Time, error) { return b.at, nil }

// restartListEnv points list at a registry whose boot time is boot.
func restartListEnv(t *testing.T, boot time.Time) *listEnv {
	t.Helper()
	e := newListEnv(t)
	saved := newLister
	newLister = func() (*registry.Registry, error) {
		return registry.Open(e.dir,
			registry.WithWindowLister(restartNoWindows{}),
			registry.WithProcessLister(restartNoProcs{}), registry.WithExternalSource(nil), registry.WithPIDProber(nil),
			registry.WithBootTime(restartBootAt{at: boot})), nil
	}
	t.Cleanup(func() { newLister = saved })
	savedPrune := pruneLaunchers
	pruneLaunchers = func([]registry.Entry) {}
	t.Cleanup(func() { pruneLaunchers = savedPrune })
	return e
}

// addRestartEntry records a running entry with the given updatedAt.
func addRestartEntry(t *testing.T, dir, name string, updated time.Time) {
	t.Helper()
	err := registry.Open(dir, registry.WithClock(func() time.Time { return updated })).Add(registry.Entry{
		Name: name, RepoPath: "/work/" + name, SessionID: "id-" + name,
		TTY: "/dev/ttys900", Status: registry.StatusRunning,
	})
	if err != nil {
		t.Fatal(err)
	}
}

// restartRow returns the text row of the session at repo.
func restartRow(out, repo string) string {
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, repo) {
			return line
		}
	}
	return ""
}

func TestReq001ListRestart(t *testing.T) {
	now := time.Now()
	e := restartListEnv(t, now.Add(-30*time.Minute))
	addRestartEntry(t, e.dir, "ended", now.Add(-time.Hour))
	addRestartEntry(t, e.dir, "closed", now.Add(-10*time.Minute))

	out, errOut, code := run("list")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if row := restartRow(out, "/work/ended"); !strings.Contains(row, "exited (restart)") {
		t.Errorf("ended row %q: want exited (restart)", row)
	}
	if row := restartRow(out, "/work/closed"); !strings.Contains(row, "exited") || strings.Contains(row, "restart") {
		t.Errorf("closed row %q: want exited without restart", row)
	}

	out, errOut, code = run("list", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Sessions []struct {
			Name           string
			Status         string
			EndedAtRestart bool `json:"endedAtRestart"`
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("stdout %q: %v", out, err)
	}
	flags := map[string]bool{}
	for _, s := range got.Sessions {
		if s.Status != "exited" {
			t.Errorf("%s: status %q, want exited", s.Name, s.Status)
		}
		flags[s.Name] = s.EndedAtRestart
	}
	if len(flags) != 2 || !flags["ended"] || flags["closed"] {
		t.Fatalf("endedAtRestart by session %v, want ended true and closed false", flags)
	}
}
