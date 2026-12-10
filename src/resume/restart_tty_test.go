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
