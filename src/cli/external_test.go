package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// fakeExternals serves a fixed list of live Claude Code sessions.
type fakeExternals struct {
	list []registry.External
	err  error
}

func (f fakeExternals) Externals() ([]registry.External, error) { return f.list, f.err }

// externalEnv is a list environment with two projects and four live sessions:
// one in a project folder, one elsewhere, one below a project folder, and one
// whose id the registry holds.
func externalEnv(t *testing.T) *listEnv {
	t.Helper()
	e := newListEnv(t)
	store, err := projectStore()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"app", "api"} {
		if err := store.Add(name, "/work/"+name); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Remove(name) })
	}
	e.add(t, "api", true)
	e.externals = fakeExternals{list: []registry.External{
		{PID: 100, SessionID: "e100", CWD: "/work/app", Status: registry.StatusRunning},
		{PID: 200, SessionID: "e200", CWD: "/elsewhere", Status: registry.StatusRunning},
		{PID: 300, SessionID: "e300", CWD: "/work/app/sub", Status: registry.StatusRunning},
		{PID: 400, SessionID: "id-api", CWD: "/work/api", Status: registry.StatusRunning},
		{PID: 500, SessionID: "e500", CWD: "/work/app/", Status: registry.StatusWaiting},
	}}
	return e
}

func TestReq002ListShowsOnlyExternalsOfAProjectFolder(t *testing.T) {
	externalEnv(t)
	out, errOut, code := run("list", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	var got struct {
		Sessions []struct {
			Name     string `json:"name"`
			RepoPath string `json:"repoPath"`
			Status   string `json:"status"`
			External *bool  `json:"external"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, s := range got.Sessions {
		names[s.Name] = true
		if s.Name == "api" && s.External != nil {
			t.Errorf("a registry row holds external: %v", *s.External)
		}
		if strings.HasPrefix(s.Name, "external-") && (s.External == nil || !*s.External) {
			t.Errorf("%s lacks external true", s.Name)
		}
	}
	want := map[string]bool{"api": true, "external-100": true, "external-500": true}
	if len(names) != len(want) {
		t.Fatalf("rows = %v, want %v", names, want)
	}
	for n := range want {
		if !names[n] {
			t.Errorf("rows = %v, missing %s", names, n)
		}
	}
}

func TestReq002ListTextLabelsAnExternalRow(t *testing.T) {
	externalEnv(t)
	out, _, code := run("list")
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	var line string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "external-100") {
			line = l
		}
	}
	if !strings.Contains(line, "running") || !strings.Contains(line, "/work/app") || !strings.HasSuffix(line, "external") {
		t.Fatalf("external row = %q", line)
	}
}

func TestReq002PruneAndDropLeaveExternalRows(t *testing.T) {
	externalEnv(t)
	out, _, code := run("list", "--prune", "--json")
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	var got struct {
		Sessions []struct{ Name string } `json:"sessions"`
		Pruned   []string                `json:"pruned"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Pruned) != 0 || len(got.Sessions) != 3 {
		t.Fatalf("pruned %v, sessions %v", got.Pruned, got.Sessions)
	}
}

func TestReq002AReadFailureAddsNoRow(t *testing.T) {
	e := externalEnv(t)
	e.externals = fakeExternals{err: errors.New("unreadable")}
	out, errOut, code := run("list")
	if code != 0 || errOut != "" || strings.Contains(out, "external") {
		t.Fatalf("code %d, stderr %q, out %q", code, errOut, out)
	}
}

func TestReq002BackendSessionsReturnsExternalRows(t *testing.T) {
	externalEnv(t)
	got, err := tuiBackend{}.Sessions()
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, s := range got {
		if !s.External {
			continue
		}
		found[s.Name] = true
		if s.Name == "external-500" && (s.PID != 500 || s.Status != "waiting" || s.Repo != "/work/app/") {
			t.Errorf("external row = %+v", s)
		}
	}
	if len(found) != 2 || !found["external-100"] || !found["external-500"] {
		t.Fatalf("external rows = %v", found)
	}
}

func TestReq002CloseRefusesAnExternalName(t *testing.T) {
	e := newCloseCLIEnv(t)
	_, errOut, code := run("close", "external-123")
	if code != 1 || !strings.Contains(errOut, "external-123 is a session ccl did not open. ccl cannot close it") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if len(e.term.Windows()) != 0 {
		t.Errorf("a window changed: %v", e.term.Windows())
	}
}

func TestReq002CloseOfAnUnknownNameStaysNotFound(t *testing.T) {
	newCloseCLIEnv(t)
	_, errOut, code := run("close", "nope")
	if code != 1 || strings.Contains(errOut, "did not open") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

// stubWindows lists fixed windows and records each Focus call.
type stubWindows struct {
	windows []terminal.Window
	focused []terminal.Window
}

func (s *stubWindows) List(context.Context) ([]terminal.Window, error) { return s.windows, nil }
func (s *stubWindows) Focus(_ context.Context, w terminal.Window) error {
	s.focused = append(s.focused, w)
	return nil
}

func useExternalFocuser(t *testing.T, tty string, ttyErr error, windows ...terminal.Window) *stubWindows {
	t.Helper()
	stub := &stubWindows{windows: windows}
	savedFocuser, savedTTY := newExternalFocuser, ttyOf
	newExternalFocuser = func() (windowFocuser, error) { return stub, nil }
	ttyOf = func(int) (string, error) { return tty, ttyErr }
	t.Cleanup(func() { newExternalFocuser, ttyOf = savedFocuser, savedTTY })
	return stub
}

func TestReq002FocusExternalFindsTheWindowByTTY(t *testing.T) {
	stub := useExternalFocuser(t, "/dev/ttys004", nil,
		terminal.Window{ID: "1", TTY: "/dev/ttys003"}, terminal.Window{ID: "2", TTY: "/dev/ttys004"})
	text, err := tuiBackend{}.FocusExternal(321)
	if err != nil {
		t.Fatal(err)
	}
	if len(stub.focused) != 1 || stub.focused[0].ID != "2" {
		t.Fatalf("focused = %+v, want window 2", stub.focused)
	}
	if text != "Brought session external-321 to the front." {
		t.Errorf("text = %q", text)
	}
}

func TestReq002FocusExternalWithNoMatchingWindowNamesTheSession(t *testing.T) {
	stub := useExternalFocuser(t, "/dev/ttys009", nil, terminal.Window{ID: "1", TTY: "/dev/ttys003"})
	_, err := tuiBackend{}.FocusExternal(321)
	if err == nil || !strings.Contains(err.Error(), "external-321") {
		t.Fatalf("err = %v, want one that names external-321", err)
	}
	if len(stub.focused) != 0 {
		t.Errorf("focused = %+v", stub.focused)
	}
}

func TestReq002FocusExternalWithNoTTYFails(t *testing.T) {
	stub := useExternalFocuser(t, "", errors.New("no tty"), terminal.Window{ID: "1", TTY: "/dev/ttys003"})
	if _, err := (tuiBackend{}).FocusExternal(321); err == nil {
		t.Fatal("no error")
	}
	if len(stub.focused) != 0 {
		t.Errorf("focused = %+v", stub.focused)
	}
}

func TestReq002DefaultTTYOfRejectsAPidThatIsNotPositive(t *testing.T) {
	for _, pid := range []int{0, -1} {
		if _, err := defaultTTYOf(pid); err == nil {
			t.Errorf("pid %d: no error", pid)
		}
	}
}

func TestReq002ParseTTY(t *testing.T) {
	cases := map[string]string{"ttys003\n": "/dev/ttys003", "ttys12 ": "/dev/ttys12", "??\n": "", "": "", "ttys0;ls": "", "-x": ""}
	for in, want := range cases {
		got, _ := parseTTY(in)
		if got != want {
			t.Errorf("parseTTY(%q) = %q, want %q", in, got, want)
		}
	}
}
