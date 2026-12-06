package tui

import (
	"errors"
	"strings"
	"testing"
)

// TestReq003NamePromptTakesTheBackendDefaultName covers req-003-tui-prompt.
// After a path is entered, the name prompt holds the name that the backend
// returns, not the base name of the folder.
func TestReq003NamePromptTakesTheBackendDefaultName(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		f := newFake()
		f.defaultName = "ravintio-zero"
		m := sizedAt(t, f, 100)
		m = press(typeText(press(m, "a"), "/p/ravintio/zero"), "enter")
		if f.count("defaultname /p/ravintio/zero") != 1 {
			t.Fatalf("calls = %v, want one defaultname /p/ravintio/zero", f.calls)
		}
		if m.prompt != promptName || m.input.value() != "ravintio-zero" {
			t.Errorf("name prompt = %q, want ravintio-zero:\n%s", m.input.value(), m.text())
		}
	})

	t.Run("error", func(t *testing.T) {
		f := newFake()
		f.defaultNameErr = errors.New("root file holds no absolute path")
		m := sizedAt(t, f, 100)
		m = press(typeText(press(m, "a"), "/p/ravintio/zero"), "enter")
		if f.count("defaultname /p/ravintio/zero") != 1 {
			t.Fatalf("calls = %v, want one defaultname /p/ravintio/zero", f.calls)
		}
		if m.prompt != promptName || m.input.value() != "" {
			t.Errorf("name prompt = %q, want an empty name prompt:\n%s", m.input.value(), m.text())
		}
		if !strings.Contains(m.text(), "error: root file holds no absolute path") {
			t.Errorf("the status line lacks the error:\n%s", m.text())
		}
	})
}
