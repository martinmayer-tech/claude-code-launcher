package hub

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

// fakeRunner records each launchctl call and fails a verb on demand.
type fakeRunner struct {
	calls []lifecycle.Cmd
	fail  map[string]error
}

func (f *fakeRunner) Run(_ context.Context, c lifecycle.Cmd) (string, error) {
	f.calls = append(f.calls, c)
	if len(c.Args) > 0 {
		if err := f.fail[c.Args[0]]; err != nil {
			return "launchctl said no", err
		}
	}
	return "", nil
}

func newAgent(t *testing.T) (*Agent, *fakeRunner) {
	t.Helper()
	root := t.TempDir()
	fr := &fakeRunner{fail: map[string]error{}}
	return &Agent{
		Dir: filepath.Join(root, "LaunchAgents"), Exe: "/usr/local/bin/ccl",
		LogFile: filepath.Join(root, "ccl", "logs", "hub-supervisor.log"),
		UID:     501, Home: "/Users/tester", Path: "/opt/homebrew/bin:/usr/bin:/bin", Runner: fr,
	}, fr
}

func TestReq004InstallWritesThePlist(t *testing.T) {
	a, _ := newAgent(t)
	if err := a.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(a.PlistPath())
	if err != nil {
		t.Fatal(err)
	}
	body := string(b)
	for _, want := range []string{
		"<string>com.ccl.hub-supervisor</string>",
		"<string>/usr/local/bin/ccl</string>\n\t\t<string>hub</string>\n\t\t<string>ensure</string>",
		"<key>RunAtLoad</key>\n\t<true/>",
		"<key>StartInterval</key>\n\t<integer>60</integer>",
		"<string>/Users/tester</string>",
		a.LogFile,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("plist lacks %q:\n%s", want, body)
		}
	}
	if strings.Contains(strings.ToLower(body), "http://127") || strings.Contains(body, "token") {
		t.Errorf("plist holds a token or URL:\n%s", body)
	}
	info, err := os.Stat(a.PlistPath())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("plist mode %v, err %v", info.Mode().Perm(), err)
	}
	if st, err := os.Stat(filepath.Dir(a.LogFile)); err != nil || !st.IsDir() {
		t.Fatalf("log folder missing: %v", err)
	}
}

func TestReq004PlistPassesPlutil(t *testing.T) {
	plutil, err := exec.LookPath("plutil")
	if err != nil {
		t.Skip("plutil is not available on this host")
	}
	a, _ := newAgent(t)
	if err := a.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(plutil, "-lint", a.PlistPath()).CombinedOutput(); err != nil {
		t.Fatalf("plutil -lint: %v: %s", err, out)
	}
}

func TestReq004PlistEscapesStrings(t *testing.T) {
	a, _ := newAgent(t)
	a.Home = "/Users/a&b<c>"
	if err := a.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(a.PlistPath())
	if strings.Contains(string(b), "a&b<c>") || !strings.Contains(string(b), "a&amp;b&lt;c&gt;") {
		t.Fatalf("plist did not escape the home path: %s", b)
	}
}

func TestReq004InstallAndRemoveCallLaunchctl(t *testing.T) {
	a, fr := newAgent(t)
	if err := a.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := a.Remove(context.Background()); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range fr.calls {
		if c.Path != "/bin/launchctl" {
			t.Fatalf("call %+v does not run launchctl", c)
		}
		got = append(got, strings.Join(c.Args, " "))
	}
	want := []string{
		"bootout gui/501/com.ccl.hub-supervisor",
		"bootstrap gui/501 " + a.PlistPath(),
		"bootout gui/501/com.ccl.hub-supervisor",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("calls %q, want %q", got, want)
	}
	if _, err := os.Stat(a.PlistPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Remove left the plist: %v", err)
	}
}

func TestReq004InstallIgnoresBootoutAndReturnsBootstrapFailure(t *testing.T) {
	a, fr := newAgent(t)
	fr.fail["bootout"] = errors.New("not loaded")
	if err := a.Install(context.Background()); err != nil {
		t.Fatalf("a failed bootout must not stop Install: %v", err)
	}
	fr.fail["bootstrap"] = errors.New("denied")
	err := a.Install(context.Background())
	if err == nil || !strings.Contains(err.Error(), "launchctl bootstrap failed") || !strings.Contains(err.Error(), "launchctl said no") {
		t.Fatalf("error = %v", err)
	}
}

func TestReq004RemoveToleratesAMissingPlistAndBootoutFailure(t *testing.T) {
	a, fr := newAgent(t)
	fr.fail["bootout"] = errors.New("not loaded")
	if err := a.Remove(context.Background()); err != nil {
		t.Fatalf("Remove with nothing installed: %v", err)
	}
}

func TestReq004InstallRejectsRelativePathsBeforeAnyWrite(t *testing.T) {
	for name, mutate := range map[string]func(*Agent){
		"exe": func(a *Agent) { a.Exe = "ccl" },
		"dir": func(a *Agent) { a.Dir = "LaunchAgents" },
		"log": func(a *Agent) { a.LogFile = "hub.log" },
	} {
		t.Run(name, func(t *testing.T) {
			a, fr := newAgent(t)
			dir := a.Dir
			mutate(a)
			if err := a.Install(context.Background()); err == nil {
				t.Fatal("Install must reject a relative path")
			}
			if len(fr.calls) != 0 {
				t.Fatalf("launchctl ran: %+v", fr.calls)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("Install wrote before it checked: %v", err)
			}
		})
	}
}
