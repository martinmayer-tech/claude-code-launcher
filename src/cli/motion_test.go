package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// motionData points the data folder at a temporary folder.
func motionData(t *testing.T) string {
	t.Helper()
	data := t.TempDir()
	saved := projectDataDir
	projectDataDir = func() (string, error) { return data, nil }
	t.Cleanup(func() { projectDataDir = saved })
	return data
}

// startedWith swaps the starter for one that records the context it gets.
func startedWith(t *testing.T) *[]Context {
	t.Helper()
	var got []Context
	savedStart, savedTerm := startTUI, stdoutIsTerminal
	startTUI = func(ctx *Context) error { got = append(got, *ctx); return nil }
	stdoutIsTerminal = func(any) bool { return true }
	t.Cleanup(func() { startTUI, stdoutIsTerminal = savedStart, savedTerm })
	return &got
}

func TestReq003TUICommandPassesTheFlag(t *testing.T) {
	got := startedWith(t)
	if _, _, code := run("tui", "--no-motion"); code != 0 || len(*got) != 1 || !(*got)[0].NoMotion {
		t.Fatalf("code %d, contexts %+v", code, *got)
	}
	if _, _, code := run("tui"); code != 0 || len(*got) != 2 || (*got)[1].NoMotion {
		t.Fatalf("a plain tui must keep motion: %+v", *got)
	}
}

func TestReq003BareFlagStartsTheTUI(t *testing.T) {
	got := startedWith(t)
	if _, _, code := run("--no-motion"); code != 0 || len(*got) != 1 || !(*got)[0].NoMotion {
		t.Fatalf("code %d, contexts %+v", code, *got)
	}
}

func TestReq003UnknownTUIFlagFails(t *testing.T) {
	got := startedWith(t)
	_, errOut, code := run("tui", "--fast")
	if code != 2 || len(*got) != 0 || !strings.Contains(errOut, "--no-motion") {
		t.Fatalf("code %d, starts %d, err %q", code, len(*got), errOut)
	}
}

func TestReq003FlagWinsOverTheSetting(t *testing.T) {
	data := motionData(t)
	if !motionOn(&Context{}) {
		t.Fatal("no file must mean on")
	}
	if motionOn(&Context{NoMotion: true}) {
		t.Fatal("the flag must turn motion off")
	}
	if err := os.WriteFile(filepath.Join(data, "motion"), []byte("off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if motionOn(&Context{}) {
		t.Fatal("the setting off must turn motion off")
	}
}

func TestReq003UnreadableStoreLeavesMotionOn(t *testing.T) {
	saved := projectDataDir
	projectDataDir = func() (string, error) { return "", os.ErrNotExist }
	t.Cleanup(func() { projectDataDir = saved })
	if !motionOn(&Context{}) {
		t.Fatal("an unreadable store must leave motion on")
	}
}

func TestReq005MotionCommandWritesAndReadsTheSetting(t *testing.T) {
	data := motionData(t)
	out, _, code := run("motion")
	if code != 0 || !strings.Contains(out, "motion on") {
		t.Fatalf("default: code %d, out %q", code, out)
	}
	if out, _, code = run("motion", "off"); code != 0 || !strings.Contains(out, "motion off") {
		t.Fatalf("off: code %d, out %q", code, out)
	}
	if body, err := os.ReadFile(filepath.Join(data, "motion")); err != nil || string(body) != "off\n" {
		t.Fatalf("file %q, %v", body, err)
	}
	if out, _, code = run("motion"); code != 0 || !strings.Contains(out, "motion off") {
		t.Fatalf("read back: code %d, out %q", code, out)
	}
	if out, _, code = run("--json", "motion", "on"); code != 0 || !strings.Contains(out, `"motion":"on"`) {
		t.Fatalf("json: code %d, out %q", code, out)
	}
}

func TestReq005MotionCommandRejectsOtherArguments(t *testing.T) {
	data := motionData(t)
	for _, args := range [][]string{{"motion", "maybe"}, {"motion", "on", "off"}} {
		_, errOut, code := run(args...)
		if code != 2 || !strings.Contains(errOut, "usage: ccl motion") {
			t.Errorf("%v: code %d, err %q", args, code, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(data, "motion")); err == nil {
		t.Fatal("a bad argument wrote the file")
	}
}

func TestReq005MotionCommandReportsAStoreError(t *testing.T) {
	saved := projectDataDir
	projectDataDir = func() (string, error) { return "", os.ErrNotExist }
	t.Cleanup(func() { projectDataDir = saved })
	if _, _, code := run("motion"); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	projectDataDir = func() (string, error) { return blocker, nil }
	if _, _, code := run("motion", "off"); code != 1 {
		t.Fatalf("a failed write: code %d, want 1", code)
	}
}
