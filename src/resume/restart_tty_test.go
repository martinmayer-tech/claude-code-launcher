package resume

import (
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// REQ-002 (feature 0000121-reopen-sessions-after-a-restart): a reboot reuses
// tty names, so the tty of an exited entry says nothing about its session.
func TestReq002ResumeIgnoresTheReusedTTYOfAnExitedEntry(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	err := reg.Add(registry.Entry{Name: "web", SessionID: session.ID, TTY: "/dev/ttys042", Status: registry.StatusExited, EndedAtRestart: true})
	if err != nil {
		t.Fatal(err)
	}
	h.extra["/dev/ttys042"] = []string{"-zsh", "claude --session-id other-1"}
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session, Name: "web"}); err != nil {
		t.Fatal(err)
	}
	if len(h.opened) != 1 {
		t.Fatalf("opened %d windows, want 1", len(h.opened))
	}
}

// A resume under another name leaves no marked copy of the same session.
func TestReq002ResumeUnderAnotherNameClearsTheOldFlag(t *testing.T) {
	h := newHarness(t)
	r, reg := h.resumer(t)
	err := reg.Add(registry.Entry{Name: "api-2", SessionID: session.ID, Status: registry.StatusExited, EndedAtRestart: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Resume(t.Context(), Request{Repo: "/work/api", Session: session}); err != nil {
		t.Fatal(err)
	}
	entries, err := reg.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.EndedAtRestart {
			t.Fatalf("%s still has the flag", e.Name)
		}
	}
}
