package sessions

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

func ageLaunchers(t *testing.T, dir string) {
	t.Helper()
	old := time.Now().Add(-time.Hour)
	files, _ := filepath.Glob(filepath.Join(dir, "launcher-*.sh"))
	for _, f := range files {
		if err := os.Chtimes(f, old, old); err != nil {
			t.Fatal(err)
		}
	}
}

func openFake(t *testing.T, term *terminal.Fake, name string) terminal.Window {
	t.Helper()
	w, err := term.Open(t.Context(), terminal.OpenRequest{Name: name, Dir: t.TempDir(), Command: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestReq001PruneKeepsRunningAndRemovesEnded(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "launchers")
	term := &terminal.Fake{Dir: dir}
	live := openFake(t, term, "live")
	ended := openFake(t, term, "ended")
	ageLaunchers(t, dir)
	entries := []registry.Entry{
		{Name: "live", WindowID: live.ID, TTY: live.TTY, Status: registry.StatusRunning},
		{Name: "ended", WindowID: ended.ID, TTY: ended.TTY, Status: registry.StatusExited},
	}
	if err := PruneLaunchers(t.Context(), dir, term, entries, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(live.Launcher); err != nil {
		t.Fatalf("running launcher gone: %v", err)
	}
	if _, err := os.Stat(ended.Launcher); !os.IsNotExist(err) {
		t.Fatalf("ended launcher stays: %v", err)
	}
}

func TestReq001PruneKeepsYoungLauncher(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "launchers")
	term := &terminal.Fake{Dir: dir}
	w := openFake(t, term, "fresh")
	entries := []registry.Entry{{Name: "fresh", WindowID: w.ID, TTY: w.TTY, Status: registry.StatusExited}}
	if err := PruneLaunchers(t.Context(), dir, term, entries, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.Launcher); err != nil {
		t.Fatalf("young launcher gone: %v", err)
	}
}

func TestReq001PruneRemovesNothingWhenListFails(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "launchers")
	term := &terminal.Fake{Dir: dir}
	w := openFake(t, term, "gone")
	ageLaunchers(t, dir)
	term.ListErr = errors.New("denied")
	if err := PruneLaunchers(t.Context(), dir, term, nil, time.Now()); err == nil {
		t.Fatal("want the list error")
	}
	if _, err := os.Stat(w.Launcher); err != nil {
		t.Fatalf("launcher gone after a failed list: %v", err)
	}
}
