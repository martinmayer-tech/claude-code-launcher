package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// waitStates reports the given session ids with the given Claude Code states.
type waitStates map[string]string

func (s waitStates) States() (map[string]string, error) { return s, nil }

// waitEnv holds two launcher sessions and the given external sessions. The
// session "api" started to wait 12 minutes before now. The session "run" runs
// and does not wait. The project folder "/work/app" is registered.
func waitEnv(t *testing.T, now time.Time, externals []registry.External) *listEnv {
	t.Helper()
	e := &listEnv{
		term: &terminal.Fake{Dir: filepath.Join(t.TempDir(), "launchers")},
		dir:  t.TempDir(),
	}
	store, err := projectStore()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Add("app", "/work/app"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Remove("app") })

	waiting, err := e.term.Open(t.Context(), terminal.OpenRequest{Name: "api", Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	running, err := e.term.Open(t.Context(), terminal.OpenRequest{Name: "run", Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	// The clock of this handle stamps updatedAt. The list handle below holds
	// the states, so reconciling keeps these statuses and times.
	seed := registry.Open(e.dir, registry.WithClock(func() time.Time { return now.Add(-12 * time.Minute) }))
	if err := seed.Add(registry.Entry{Name: "api", RepoPath: "/work/api", SessionID: "id-api", WindowID: waiting.ID, TTY: waiting.TTY, Status: registry.StatusWaiting}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Open(e.dir).Add(registry.Entry{Name: "run", RepoPath: "/work/run", SessionID: "id-run", WindowID: running.ID, TTY: running.TTY, Status: registry.StatusRunning}); err != nil {
		t.Fatal(err)
	}

	saved := newLister
	newLister = func() (*registry.Registry, error) {
		return registry.Open(e.dir,
			registry.WithWindowLister(sessions.WindowSource(e.term)),
			registry.WithProcessLister(claudeEverywhere{e.dir}),
			registry.WithSessionStates(waitStates{"id-api": "waiting"}),
			registry.WithExternalSource(fakeExternals{list: externals}),
		), nil
	}
	t.Cleanup(func() { newLister = saved })
	return e
}

// rowOf returns the list line that starts with the given session name.
func rowOf(out, name string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, name+" ") {
			return l
		}
	}
	return ""
}

func TestReq003WaitTime(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	saved := listNow
	listNow = func() time.Time { return now }
	t.Cleanup(func() { listNow = saved })

	externals := []registry.External{
		{PID: 500, SessionID: "e500", CWD: "/work/app", Status: registry.StatusWaiting, StatusUpdatedAt: now.Add(-3 * time.Hour)},
	}

	t.Run("list text shows the wait of both kinds", func(t *testing.T) {
		waitEnv(t, now, externals)
		out, errOut, code := run("list")
		if code != 0 || errOut != "" {
			t.Fatalf("code %d, stderr %q", code, errOut)
		}
		if line := rowOf(out, "api"); !strings.Contains(line, "waiting 12m") {
			t.Errorf("api row = %q, want waiting 12m", line)
		}
		if line := rowOf(out, "external-500"); !strings.Contains(line, "waiting 3h") {
			t.Errorf("external-500 row = %q, want waiting 3h", line)
		}
	})

	t.Run("json adds waitingSince to waiting rows only", func(t *testing.T) {
		waitEnv(t, now, externals)
		out, errOut, code := run("list", "--json")
		if code != 0 || errOut != "" {
			t.Fatalf("code %d, stderr %q", code, errOut)
		}
		var got struct {
			Sessions []struct {
				Name         string  `json:"name"`
				Status       string  `json:"status"`
				WaitingSince *string `json:"waitingSince"`
			} `json:"sessions"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("stdout %q: %v", out, err)
		}
		want := map[string]time.Time{"api": now.Add(-12 * time.Minute), "external-500": now.Add(-3 * time.Hour)}
		for _, s := range got.Sessions {
			switch {
			case s.Name == "run":
				if s.WaitingSince != nil {
					t.Errorf("running row holds waitingSince %q", *s.WaitingSince)
				}
			case want[s.Name].IsZero():
				t.Errorf("unexpected row %q", s.Name)
			default:
				if s.Status != "waiting" || s.WaitingSince == nil {
					t.Fatalf("%s row = %+v, want status waiting with waitingSince", s.Name, s)
				}
				start, err := time.Parse(time.RFC3339, *s.WaitingSince)
				if err != nil {
					t.Fatalf("%s waitingSince %q is not RFC 3339: %v", s.Name, *s.WaitingSince, err)
				}
				if !start.Equal(want[s.Name]) {
					t.Errorf("%s waitingSince = %v, want %v", s.Name, start, want[s.Name])
				}
			}
		}
	})

	t.Run("backend sets WaitingSince on waiting rows only", func(t *testing.T) {
		waitEnv(t, now, externals)
		got, err := tuiBackend{}.Sessions()
		if err != nil {
			t.Fatal(err)
		}
		since := map[string]time.Time{}
		for _, s := range got {
			since[s.Name] = s.WaitingSince
		}
		if len(since) != 3 {
			t.Fatalf("rows = %v, want api, run, and external-500", since)
		}
		if !since["api"].Equal(now.Add(-12 * time.Minute)) {
			t.Errorf("api WaitingSince = %v, want 12 minutes before now", since["api"])
		}
		if !since["external-500"].Equal(now.Add(-3 * time.Hour)) {
			t.Errorf("external-500 WaitingSince = %v, want 3 hours before now", since["external-500"])
		}
		if !since["run"].IsZero() {
			t.Errorf("run WaitingSince = %v, want zero", since["run"])
		}
	})
}
