package terminal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runContract checks any Terminal against the same cases. The factory
// returns a Terminal that uses dir as its launcher folder.
func runContract(t *testing.T, newTerminal func(t *testing.T, dir string) Terminal) {
	t.Helper()
	newCase := func(t *testing.T) (Terminal, string) {
		dir := filepath.Join(t.TempDir(), "launchers")
		return newTerminal(t, dir), dir
	}
	// open starts a window that sleeps, so a real window stays open until Close.
	open := func(t *testing.T, term Terminal, name, work string) Window {
		t.Helper()
		w, err := term.Open(t.Context(), OpenRequest{Name: name, Dir: work, Command: "/bin/sleep", Args: []string{"30"}})
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		t.Cleanup(func() { _ = term.Close(context.WithoutCancel(t.Context()), w) })
		return w
	}

	t.Run("open returns the id, the tty, the title, and a 0700 launcher", func(t *testing.T) {
		term, dir := newCase(t)
		w := open(t, term, "api", t.TempDir())
		if w.ID == "" || !strings.HasPrefix(w.TTY, "/dev/tty") {
			t.Fatalf("window %+v", w)
		}
		if !strings.HasPrefix(w.Title, "ccl:api:") || len(w.Title) != len("ccl:api:")+36 {
			t.Fatalf("title %q", w.Title)
		}
		info, err := os.Stat(w.Launcher)
		if err != nil || info.Mode().Perm() != 0o700 || filepath.Dir(w.Launcher) != dir {
			t.Fatalf("launcher %s: %v, %v", w.Launcher, info, err)
		}
	})

	t.Run("a hostile name and folder stay one word", func(t *testing.T) {
		term, _ := newCase(t)
		name := `it's "a b" $(touch PWNED) ` + "`x`"
		work, err := os.MkdirTemp(t.TempDir(), "it's a $(x) ")
		if err != nil {
			t.Fatal(err)
		}
		w := open(t, term, name, work)
		if !strings.HasPrefix(w.Title, "ccl:"+name+":") || len(w.Title) != len("ccl:"+name+":")+36 {
			t.Fatalf("title %q does not hold the name unchanged", w.Title)
		}
		script, err := os.ReadFile(w.Launcher)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(script), "cd -- "+shellQuote(work)+" ||") {
			t.Fatalf("launcher does not quote the folder as one word:\n%s", script)
		}
		if _, err := os.Stat(filepath.Join(work, "PWNED")); err == nil {
			t.Fatal("a hostile value ran code")
		}
	})

	t.Run("two windows get different ids and titles", func(t *testing.T) {
		term, _ := newCase(t)
		a, b := open(t, term, "api", t.TempDir()), open(t, term, "api", t.TempDir())
		if a.ID == b.ID || a.Title == b.Title || a.Launcher == b.Launcher {
			t.Fatalf("windows %+v and %+v", a, b)
		}
	})

	t.Run("close removes the launcher and a second close reports not found", func(t *testing.T) {
		term, _ := newCase(t)
		w := open(t, term, "api", t.TempDir())
		if err := term.Close(t.Context(), w); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if _, err := os.Stat(w.Launcher); err == nil {
			t.Fatal("launcher left behind")
		}
		if err := term.Close(t.Context(), w); !errors.Is(err, ErrWindowNotFound) {
			t.Fatalf("second Close: %v, want ErrWindowNotFound", err)
		}
	})

	t.Run("an invalid request writes nothing", func(t *testing.T) {
		term, dir := newCase(t)
		_, err := term.Open(t.Context(), OpenRequest{Name: "a\nb", Dir: t.TempDir(), Command: "claude"})
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("err %v, want ErrInvalid", err)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Fatalf("wrote %v", entries)
		}
	})
}

func TestReq005ContractFake(t *testing.T) {
	runContract(t, func(_ *testing.T, dir string) Terminal { return &Fake{Dir: dir} })
}

func TestReq005ContractAdapterWithEmulatedTerminal(t *testing.T) {
	runContract(t, func(_ *testing.T, dir string) Terminal {
		return &AppleScript{Dir: dir, Runner: newEmuRunner()}
	})
}

func TestReq005ContractRealTerminal(t *testing.T) {
	if os.Getenv("CCL_E2E") != "1" {
		t.Skip("set CCL_E2E=1 to open real Terminal windows. This needs the Automation grant.")
	}
	runContract(t, func(_ *testing.T, dir string) Terminal { return &AppleScript{Dir: dir} })
}
