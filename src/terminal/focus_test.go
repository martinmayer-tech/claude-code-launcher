package terminal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The compile-time checks that both types implement Focuser.
var (
	_ Focuser = &AppleScript{}
	_ Focuser = &Fake{}
)

func TestReq001FocusArgv(t *testing.T) {
	r := &stubRunner{}
	a, dir := newAdapter(t, r)
	if err := a.Focus(t.Context(), Window{ID: "42"}); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 1 {
		t.Fatalf("%d calls, want 1", len(r.calls))
	}
	c := r.calls[0]
	if c.name != "/usr/bin/osascript" || len(c.args) != 2 ||
		c.args[0] != filepath.Join(dir, "focus.applescript") || c.args[1] != "42" {
		t.Fatalf("call %+v", c)
	}
}

func TestReq001FocusWritesTheFixedScript(t *testing.T) {
	a, dir := newAdapter(t, &stubRunner{})
	if err := a.Focus(t.Context(), Window{ID: "42"}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "focus.applescript"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != focusScript {
		t.Fatal("the script file differs from the embedded source")
	}
}

func TestReq001FocusRejectsABadID(t *testing.T) {
	r := &stubRunner{}
	a, _ := newAdapter(t, r)
	for _, id := range []string{"", "4 2", "-1", "x", "1; do"} {
		if err := a.Focus(t.Context(), Window{ID: id}); !errors.Is(err, ErrInvalid) {
			t.Fatalf("id %q: err %v, want ErrInvalid", id, err)
		}
	}
	if len(r.calls) != 0 {
		t.Fatalf("%d runner calls, want 0", len(r.calls))
	}
}

func TestReq001FocusFakeRecordsAKnownWindow(t *testing.T) {
	f := &Fake{Dir: filepath.Join(t.TempDir(), "launchers")}
	w, err := f.Open(t.Context(), openReq(t, "a"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Focus(t.Context(), w); err != nil {
		t.Fatal(err)
	}
	if got := f.Focused(); len(got) != 1 || got[0] != w.ID {
		t.Fatalf("focused %v, want [%s]", got, w.ID)
	}
	err = f.Focus(t.Context(), Window{ID: "99"})
	if !errors.Is(err, ErrWindowNotFound) {
		t.Fatalf("err %v, want ErrWindowNotFound", err)
	}
	if got := f.Focused(); len(got) != 1 {
		t.Fatalf("focused %v, want one entry", got)
	}
	f.Focused()[0] = "changed"
	if got := f.Focused(); got[0] != w.ID {
		t.Fatal("Focused returned the internal slice")
	}
}

func TestReq001FocusScriptHoldsNoPlaceholder(t *testing.T) {
	if strings.TrimSpace(focusScript) == "" {
		t.Fatal("focusScript is empty")
	}
	for _, bad := range []string{"TODO", "FIXME", "XXX", "{{", "%s", "PLACEHOLDER"} {
		if strings.Contains(focusScript, bad) {
			t.Fatalf("focusScript holds %q", bad)
		}
	}
	for _, want := range []string{"count of argv", "index of", "activate"} {
		if !strings.Contains(focusScript, want) {
			t.Fatalf("focusScript lacks %q", want)
		}
	}
}
