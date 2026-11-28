package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

func TestReq002InstallThenUninstallLeavesNoFile(t *testing.T) {
	r := newRig(t)
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	seedLegacy(t, r)
	// Data that ccl writes later, as the registry does.
	if err := os.WriteFile(filepath.Join(r.data, "sessions.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := r.inst.Uninstall(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if got := files(t, r.home); len(got) != 0 {
		t.Fatalf("files remain: %v", got)
	}
	if len(res.Removed) < 3 {
		t.Fatalf("removed %v", res.Removed)
	}
	if !r.runner.seen("/bin/launchctl", "bootout") {
		t.Error("the agent was not unloaded")
	}
}

func TestReq002KeepDataLeavesTheRegistry(t *testing.T) {
	r := newRig(t)
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	seedLegacy(t, r)
	reg := filepath.Join(r.data, "sessions.json")
	if err := os.WriteFile(reg, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.inst.Uninstall(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(reg); err != nil {
		t.Fatalf("registry gone: %v", err)
	}
	for _, p := range []string{
		filepath.Join(r.home, ".local", "bin", "ccl"),
		filepath.Join(r.home, "Library", "LaunchAgents", "com.ccl.hub-supervisor.plist"),
	} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s remains: %v", p, err)
		}
	}
}

func TestReq002UninstallRefusesWhileAJobIsOpen(t *testing.T) {
	r := newRig(t)
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	r.open = true
	before := len(files(t, r.home))
	if _, err := r.inst.Uninstall(context.Background(), false); !errors.Is(err, ErrJobOpen) {
		t.Fatalf("err %v", err)
	}
	if after := len(files(t, r.home)); after != before {
		t.Fatalf("files %d -> %d", before, after)
	}
}

func TestReq002UninstallWithNothingInstalled(t *testing.T) {
	r := newRig(t)
	res, err := r.inst.Uninstall(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 0 {
		t.Fatalf("removed %v", res.Removed)
	}
}

func TestReq002UninstallKeepsFoldersThatHoldOtherFiles(t *testing.T) {
	r := newRig(t)
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(r.home, "Library", "LaunchAgents", "other.plist")
	if err := os.MkdirAll(filepath.Dir(other), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.inst.Uninstall(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatalf("other plist gone: %v", err)
	}
}

func TestReq002UninstallRefusesADataFolderOutsideHome(t *testing.T) {
	r := newRig(t)
	outside := filepath.Join(t.TempDir(), "ccl")
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	r.inst.DataDir = outside
	if _, err := r.inst.Uninstall(context.Background(), false); err == nil {
		t.Fatal("expected a refusal")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("outside folder removed: %v", err)
	}
	r.inst.DataDir = filepath.Join(r.home, "notccl")
	if _, err := r.inst.Uninstall(context.Background(), false); err == nil {
		t.Fatal("expected a refusal for a folder that is not named ccl")
	}
}

func TestReq002UninstallReportsAJobCheckFailure(t *testing.T) {
	r := newRig(t)
	r.inst.JobOpen = func() (bool, error) { return false, errors.New("unreadable") }
	if _, err := r.inst.Uninstall(context.Background(), false); err == nil {
		t.Fatal("expected an error")
	}
}

func TestReq002UninstallIgnoresABootoutFailure(t *testing.T) {
	r := newRig(t)
	if _, err := r.inst.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	r.runner.fn = func(lifecycle.Cmd) (string, error) { return "not loaded", errors.New("exit 3") }
	if _, err := r.inst.Uninstall(context.Background(), false); err != nil {
		t.Fatal(err)
	}
}
