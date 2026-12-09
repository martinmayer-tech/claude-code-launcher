package tui

import (
	"slices"
	"strings"
	"testing"
)

func externalFake() *fakeBackend {
	f := newFake()
	f.projects = []Project{{Name: "alpha", Path: "/p/alpha"}}
	f.sessions = []Session{
		{Name: "a1", Repo: "/p/alpha", Status: "running"},
		{Name: "external-4242", Repo: "/p/alpha", Status: "running", External: true, PID: 4242},
	}
	return f
}

// onExternal returns a model with the cursor on the external row.
func onExternal(t *testing.T, f *fakeBackend) Model {
	t.Helper()
	m := press(sizedAt(t, f, 100), "tab", "down")
	f.calls = nil
	return m
}

func TestReq003ExternalRowShowsTheLabel(t *testing.T) {
	m := sizedAt(t, externalFake(), 100)
	text := m.text()
	var ext, own string
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.Contains(line, "external-4242"):
			ext = line
		case strings.Contains(line, " a1 "):
			own = line
		}
	}
	if !strings.Contains(ext, "running") || !strings.Contains(strings.Replace(ext, "external-4242", "", 1), "external") {
		t.Errorf("external row = %q", ext)
	}
	if own == "" || strings.Contains(own, "external") {
		t.Errorf("a registry row shows the label: %q", own)
	}
}

func TestReq003EnterOnAnExternalRowFocusesByPid(t *testing.T) {
	f := externalFake()
	m := press(onExternal(t, f), "enter")
	if !slices.Contains(f.calls, "focus-external 4242") {
		t.Errorf("calls = %v, want focus-external 4242", f.calls)
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "open") || c == "focus external-4242" {
			t.Errorf("unexpected call %q", c)
		}
	}
	if !strings.Contains(m.status, "Brought session external-4242") {
		t.Errorf("status = %q", m.status)
	}
}

func TestReq003EnterOnAWaitingExternalRowFocuses(t *testing.T) {
	f := externalFake()
	f.sessions[1].Status = "waiting"
	press(onExternal(t, f), "enter")
	if !slices.Contains(f.calls, "focus-external 4242") {
		t.Errorf("calls = %v", f.calls)
	}
}

func TestReq003CRemoveAndResumeRefuseAnExternalRow(t *testing.T) {
	for key, verb := range map[string]string{"c": "close", "x": "remove", "r": "resume"} {
		f := externalFake()
		m := press(onExternal(t, f), key)
		want := "external-4242 is a session ccl did not open. ccl cannot " + verb + " it"
		if m.status != want {
			t.Errorf("%s: status = %q, want %q", key, m.status, want)
		}
		if m.confirmClose != "" || m.confirmForget != "" {
			t.Errorf("%s: a confirmation is pending", key)
		}
		if len(f.calls) != 0 {
			t.Errorf("%s: calls = %v, want none", key, f.calls)
		}
	}
}

func TestReq003RegistryRowsStillCloseRemoveAndResume(t *testing.T) {
	f := externalFake()
	f.sessions[0].Status = "exited"
	m := press(sizedAt(t, f, 100), "tab")
	if m = press(m, "x"); m.confirmForget != "a1" {
		t.Errorf("x did not ask to remove a1: %q", m.status)
	}
	m = press(sizedAt(t, f, 100), "tab", "c")
	if m.confirmClose != "a1" {
		t.Errorf("c did not ask to close a1: %q", m.status)
	}
}

func TestReq003ResumeInTheProjectsPaneStillWorks(t *testing.T) {
	f := externalFake()
	m := sizedAt(t, f, 100)
	f.calls = nil
	press(m, "r")
	if !slices.Contains(f.calls, "past alpha") {
		t.Errorf("calls = %v, want past alpha", f.calls)
	}
}
