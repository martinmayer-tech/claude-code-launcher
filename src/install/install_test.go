package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// fakeRunner records every command. fn may fail a command.
type fakeRunner struct {
	mu    sync.Mutex
	calls []lifecycle.Cmd
	fn    func(lifecycle.Cmd) (string, error)
}

func (f *fakeRunner) Run(_ context.Context, c lifecycle.Cmd) (string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, c)
	f.mu.Unlock()
	if f.fn != nil {
		return f.fn(c)
	}
	return "", nil
}

func (f *fakeRunner) seen(path string, arg string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c.Path != path {
			continue
		}
		for _, a := range c.Args {
			if a == arg {
				return true
			}
		}
	}
	return false
}

// rig builds an Installer over a temporary HOME.
type rig struct {
	home, data, src string
	runner          *fakeRunner
	inst            *Installer
	open            bool
}

func newRig(t *testing.T) *rig {
	t.Helper()
	home := t.TempDir()
	r := &rig{home: home, data: filepath.Join(home, "Library", "Application Support", "ccl"), runner: &fakeRunner{}}
	r.src = filepath.Join(t.TempDir(), "ccl-build")
	if err := os.WriteFile(r.src, []byte("#!binary\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.inst = &Installer{
		Home: home, DataDir: r.data, Exe: r.src, Runner: r.runner, UID: 501,
		JobOpen: func() (bool, error) { return r.open, nil },
	}
	return r
}

func files(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestReq001InstallPlacesAndSignsTheBinary(t *testing.T) {
	r := newRig(t)
	res, err := r.inst.Install(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(r.home, ".local", "bin", "ccl")
	info, err := os.Stat(bin)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("binary %v, %v", info, err)
	}
	if res.Binary != bin || res.Identity != "-" {
		t.Fatalf("result %+v", res)
	}
	var sign lifecycle.Cmd
	for _, c := range r.runner.calls {
		if c.Path == codesign {
			sign = c
		}
	}
	if strings.Join(sign.Args, " ") != "--force --sign - "+bin {
		t.Fatalf("codesign args %q", sign.Args)
	}
}

func TestReq001InstallTwiceIsSafe(t *testing.T) {
	r := newRig(t)
	for i := 0; i < 2; i++ {
		if _, err := r.inst.Install(context.Background()); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
}

func TestReq001InstallUsesTheSigningIdentity(t *testing.T) {
	r := newRig(t)
	r.inst.SignID = "Developer ID Application: A B (T1)"
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, c := range r.runner.calls {
		if c.Path == codesign {
			if len(c.Args) != 4 || c.Args[2] != "Developer ID Application: A B (T1)" {
				t.Fatalf("codesign args %q", c.Args)
			}
			return
		}
	}
	t.Fatal("codesign never ran")
}

func TestReq001InstallRejectsABadIdentity(t *testing.T) {
	for _, id := range []string{"a;rm -rf /", "-bad", "x\ny", strings.Repeat("a", 129), "$(id)"} {
		r := newRig(t)
		r.inst.SignID = id
		_, err := r.inst.Install(context.Background())
		if !errors.Is(err, ErrBadIdentity) {
			t.Errorf("%q: err %v", id, err)
		}
		if got := files(t, r.home); len(got) != 0 {
			t.Errorf("%q wrote %v", id, got)
		}
		if len(r.runner.calls) != 0 {
			t.Errorf("%q ran %v", id, r.runner.calls)
		}
	}
}

func TestReq001InstallRemovesTheCopyWhenSigningFails(t *testing.T) {
	r := newRig(t)
	r.runner.fn = func(c lifecycle.Cmd) (string, error) {
		if c.Path == codesign {
			return "no identity found", errors.New("exit 1")
		}
		return "", nil
	}
	_, err := r.inst.Install(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no identity found") {
		t.Fatalf("err %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(r.home, ".local", "bin", "ccl")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("binary remains: %v", statErr)
	}
}

func TestReq001InstallRefusesWhileAJobIsOpen(t *testing.T) {
	r := newRig(t)
	r.open = true
	_, err := r.inst.Install(context.Background())
	if !errors.Is(err, ErrJobOpen) {
		t.Fatalf("err %v", err)
	}
	if got := files(t, r.home); len(got) != 0 {
		t.Fatalf("wrote %v", got)
	}
}

func TestReq001InstallNeedsARealSourceBinary(t *testing.T) {
	r := newRig(t)
	r.inst.Exe = filepath.Join(r.home, "missing")
	if _, err := r.inst.Install(context.Background()); err == nil {
		t.Fatal("expected an error")
	}
	r.inst.Exe = "relative/ccl"
	if _, err := r.inst.Install(context.Background()); err == nil {
		t.Fatal("expected an error for a relative path")
	}
}

func TestReq001InstallReportsAJobCheckFailure(t *testing.T) {
	r := newRig(t)
	r.inst.JobOpen = func() (bool, error) { return false, errors.New("job file unreadable") }
	if _, err := r.inst.Install(context.Background()); err == nil || !strings.Contains(err.Error(), "unreadable") {
		t.Fatalf("err %v", err)
	}
}

// seedLegacy writes the four hub paths and the old plist.
func seedLegacy(t *testing.T, r *rig) []string {
	t.Helper()
	paths := []string{
		filepath.Join(r.data, "hub", "CLAUDE.md"),
		filepath.Join(r.data, "hub-health.json"),
		filepath.Join(r.data, "logs", "hub-supervisor.log"),
		LegacyPlist(r.home),
	}
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return paths
}

func TestReq001InstallRemovesAnOldHubInstall(t *testing.T) {
	r := newRig(t)
	paths := seedLegacy(t, r)
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !r.runner.seen("/bin/launchctl", "gui/501/com.ccl.hub-supervisor") {
		t.Error("the supervisor job was not booted out")
	}
	paths[0] = filepath.Join(r.data, "hub")
	for _, p := range paths {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s remains: %v", p, err)
		}
	}
	if r.runner.seen("/bin/launchctl", "bootstrap") {
		t.Error("install loaded a launch agent")
	}
}

func TestReq001InstallOnACleanMacSucceeds(t *testing.T) {
	r := newRig(t)
	r.runner.fn = func(c lifecycle.Cmd) (string, error) {
		if c.Path == "/bin/launchctl" {
			return "not loaded", errors.New("exit 3")
		}
		return "", nil
	}
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestReq001InstallReportsARemovalFailure(t *testing.T) {
	r := newRig(t)
	if err := os.MkdirAll(filepath.Join(r.data, "hub"), 0o755); err != nil {
		t.Fatal(err)
	}
	// An unwritable parent makes RemoveAll fail on the child.
	if err := os.WriteFile(filepath.Join(r.data, "hub", "f"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(r.data, "hub"), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(r.data, "hub"), 0o700) })
	if os.Geteuid() == 0 {
		t.Skip("root ignores file modes")
	}
	if _, err := r.inst.Install(context.Background()); err == nil || !strings.Contains(err.Error(), "hub") {
		t.Fatalf("err %v", err)
	}
}

func TestReq001BinaryPath(t *testing.T) {
	if got := BinaryPath("/home/x"); got != "/home/x/.local/bin/ccl" {
		t.Fatal(got)
	}
}

func TestReq003InstallDropsTheHubEntry(t *testing.T) {
	r := newRig(t)
	reg := registry.Open(r.data)
	hub := filepath.Join(r.data, "hub")
	for _, e := range []registry.Entry{
		{Name: "hub", RepoPath: hub},
		{Name: "api", RepoPath: "/work/api"},
	} {
		if err := reg.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	r.inst.Registry = reg
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := reg.List()
	if err != nil || len(got) != 1 || got[0].Name != "api" {
		t.Fatalf("entries %+v, err %v", got, err)
	}
}

func TestReq003InstallRunsWithNoRegistry(t *testing.T) {
	r := newRig(t)
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
}
