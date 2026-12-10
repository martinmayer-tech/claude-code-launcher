package cli

import (
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// REQ-002 (feature 0000121-reopen-sessions-after-a-restart): a session that
// the human closes is no longer one to reopen after a restart.
func TestReq002CloseClearsTheRestartFlag(t *testing.T) {
	closers := map[string]func() error{
		"command": func() error {
			_, errOut, code := run("close", "api")
			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, errOut)
			}
			return nil
		},
		"tui": func() error {
			_, err := (tuiBackend{}).Close("api")
			return err
		},
	}
	for label, closeIt := range closers {
		e := newCloseCLIEnv(t)
		e.add(t, "api")
		list, err := e.reg.List()
		if err != nil {
			t.Fatal(err)
		}
		e.procs.byTTY[list[0].TTY] = nil
		if err := e.reg.Update("api", func(x *registry.Entry) {
			x.Status, x.EndedAtRestart = registry.StatusExited, true
		}); err != nil {
			t.Fatal(err)
		}
		if err := closeIt(); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		list, err = e.reg.List()
		if err != nil || len(list) != 1 || list[0].EndedAtRestart {
			t.Fatalf("%s: entries %+v, err %v", label, list, err)
		}
	}
}
