package tui

import (
	"fmt"
	"strings"
	"testing"
)

func untrustedFake() *fakeBackend {
	f := newFake()
	f.projectErr = fmt.Errorf("%w: /p/demo", ErrNotTrusted)
	return f
}

func TestReq002UntrustedAddShowsTheOffer(t *testing.T) {
	f := untrustedFake()
	m := sizedAt(t, f, 120)
	m = press(typeText(press(m, "a"), "/p/demo"), "enter", "enter")
	text := m.text()
	if !strings.Contains(text, "/p/demo is not trusted by Claude Code") || !strings.Contains(text, "enter") || !strings.Contains(text, "Any other key cancels") {
		t.Errorf("the offer is missing:\n%s", text)
	}
	if f.count("addtrust /p/demo demo") != 0 {
		t.Errorf("the offer called the trust add: %v", f.calls)
	}
}

func TestReq002SecondEnterWaitsAndAdds(t *testing.T) {
	f := untrustedFake()
	m := sizedAt(t, f, 120)
	m = press(typeText(press(m, "a"), "/p/demo"), "enter", "enter")
	f.projectErr = nil
	m = press(m, "enter")
	if f.count("addtrust /p/demo demo") != 1 {
		t.Fatalf("calls: %v", f.calls)
	}
	if !strings.Contains(m.text(), "added demo") {
		t.Errorf("the status line lacks the result:\n%s", m.text())
	}
}

func TestReq002WaitStatusNamesTheFolder(t *testing.T) {
	f := untrustedFake()
	m := sizedAt(t, f, 120)
	m = press(typeText(press(m, "a"), "/p/demo"), "enter", "enter")
	next, _ := m.Update(keyOf("enter"))
	if got := next.(Model).status; !strings.Contains(got, "Waiting up to 2 minutes") || !strings.Contains(got, "/p/demo") {
		t.Errorf("status = %q", got)
	}
}

func TestReq002AnyOtherKeyCancelsTheOffer(t *testing.T) {
	f := untrustedFake()
	m := sizedAt(t, f, 120)
	m = press(typeText(press(m, "a"), "/p/demo"), "enter", "enter", "esc")
	if f.count("addtrust /p/demo demo") != 0 || !strings.Contains(m.text(), "add cancelled") {
		t.Errorf("calls %v:\n%s", f.calls, m.text())
	}
	press(m, "enter")
	if f.count("addtrust /p/demo demo") != 0 {
		t.Errorf("a later enter reused the cancelled offer: %v", f.calls)
	}
}

func TestReq002TimeoutShowsTheError(t *testing.T) {
	f := untrustedFake()
	m := sizedAt(t, f, 120)
	m = press(typeText(press(m, "a"), "/p/demo"), "enter", "enter")
	f.trustErr = fmt.Errorf("folder is not trusted by Claude Code: /p/demo")
	m = press(m, "enter")
	if !strings.Contains(m.text(), "error: folder is not trusted by Claude Code: /p/demo") {
		t.Errorf("the status line lacks the error:\n%s", m.text())
	}
}
