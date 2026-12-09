package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// stubFocuser records each window that Focus receives.
type stubFocuser struct{ got []terminal.Window }

func (s *stubFocuser) Focus(_ context.Context, w terminal.Window) error {
	s.got = append(s.got, w)
	return nil
}

// useFocuser swaps newFocuser for a stub over a temporary registry.
func useFocuser(t *testing.T) (*registry.Registry, *stubFocuser) {
	t.Helper()
	reg := registry.Open(t.TempDir())
	stub := &stubFocuser{}
	saved := newFocuser
	newFocuser = func() (*sessionFocuser, error) {
		return &sessionFocuser{Terminal: stub, Registry: reg}, nil
	}
	t.Cleanup(func() { newFocuser = saved })
	return reg, stub
}

func TestReq002BackendFocusCallsTheTerminalWithTheEntryWindow(t *testing.T) {
	reg, stub := useFocuser(t)
	if err := reg.Add(registry.Entry{Name: "a", WindowID: "7", TTY: "/dev/ttys007"}); err != nil {
		t.Fatal(err)
	}
	text, err := tuiBackend{}.Focus("a")
	if err != nil {
		t.Fatal(err)
	}
	if len(stub.got) != 1 || stub.got[0].ID != "7" || stub.got[0].TTY != "/dev/ttys007" {
		t.Errorf("focused = %+v, want window 7 on /dev/ttys007", stub.got)
	}
	if text != "Brought session a to the front." {
		t.Errorf("text = %q", text)
	}
}

func TestReq002BackendFocusUnknownSessionWrapsNotFound(t *testing.T) {
	_, stub := useFocuser(t)
	_, err := tuiBackend{}.Focus("a")
	if !errors.Is(err, registry.ErrNotFound) {
		t.Fatalf("err = %v, want registry.ErrNotFound", err)
	}
	if len(stub.got) != 0 {
		t.Errorf("the terminal got a call: %+v", stub.got)
	}
}

func TestReq002BackendFocusRefusesAnEntryWithNoWindowID(t *testing.T) {
	reg, stub := useFocuser(t)
	if err := reg.Add(registry.Entry{Name: "a"}); err != nil {
		t.Fatal(err)
	}
	_, err := tuiBackend{}.Focus("a")
	if err == nil || !strings.Contains(err.Error(), "a") {
		t.Fatalf("err = %v, want an error that names the session", err)
	}
	if len(stub.got) != 0 {
		t.Errorf("the terminal got a call: %+v", stub.got)
	}
}
