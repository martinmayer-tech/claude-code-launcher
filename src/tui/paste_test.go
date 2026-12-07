package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// paste sends a paste event and runs the commands it starts.
func paste(m Model, text string) Model {
	next, cmd := m.Update(tea.PasteMsg{Content: text})
	return run(next.(Model), cmd)
}

// openPrompt starts a prompt by its keys and returns the model.
func openPrompt(t *testing.T, keys ...string) Model {
	t.Helper()
	return press(started(t, newFake()), keys...)
}

func TestReq001APasteFillsEachPrompt(t *testing.T) {
	cases := map[string][]string{
		"path":   {"a"},
		"rename": {"e"},
		"filter": {"/"},
	}
	for name, keys := range cases {
		t.Run(name, func(t *testing.T) {
			m := openPrompt(t, keys...)
			m.input.set("")
			m = paste(m, "/tmp/demo")
			if got := m.input.value(); got != "/tmp/demo" {
				t.Fatalf("field = %q", got)
			}
		})
	}
	t.Run("name", func(t *testing.T) {
		b := newFake()
		b.defaultName = ""
		m := press(started(t, b), "a", "x", "enter")
		m.input.set("")
		m = paste(m, "demo")
		if got := m.input.value(); got != "demo" {
			t.Fatalf("field = %q", got)
		}
	})
}

func TestReq001APasteInsertsAtTheCursor(t *testing.T) {
	m := openPrompt(t, "a")
	m.input.set("ad")
	m.input.pos = 1
	m = paste(m, "bc")
	if got := m.input.value(); got != "abcd" || m.input.pos != 3 {
		t.Fatalf("field = %q at %d", got, m.input.pos)
	}
}

func TestReq001ANewlineDropsOutOfAPaste(t *testing.T) {
	m := openPrompt(t, "a")
	m = paste(m, "a\r\nb\nc\rd")
	if got := m.input.value(); got != "abcd" {
		t.Fatalf("field = %q", got)
	}
}

func TestReq001APasteIntoTheFilterNarrowsTheList(t *testing.T) {
	m := openPrompt(t, "/")
	m = paste(m, "bet")
	if m.filter != "bet" || len(m.visibleProjects()) != 1 {
		t.Fatalf("filter = %q, projects = %d", m.filter, len(m.visibleProjects()))
	}
}

func TestReq001APasteWithNoPromptDoesNothing(t *testing.T) {
	m := started(t, newFake())
	before := m.text()
	m = paste(m, "hello")
	if m.input.value() != "" || m.text() != before {
		t.Fatalf("a paste with no prompt changed the model")
	}
}

func TestReq001CtrlVReadsTheClipboardThroughTheBackend(t *testing.T) {
	b := newFake()
	b.clipboard = "/from/clipboard\nsecond"
	m := press(started(t, b), "a")
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	m = run(next.(Model), cmd)
	if got := m.input.value(); got != "/from/clipboardsecond" {
		t.Fatalf("field = %q", got)
	}
	if b.count("paste") != 1 {
		t.Fatalf("paste calls = %d", b.count("paste"))
	}
}

func TestReq001AFailedClipboardReadShowsTheError(t *testing.T) {
	b := newFake()
	b.pasteErr = errors.New("no pbpaste")
	m := press(started(t, b), "a")
	m.input.set("keep")
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	m = run(next.(Model), cmd)
	if m.input.value() != "keep" || !strings.Contains(m.status, "no pbpaste") {
		t.Fatalf("field = %q, status = %q", m.input.value(), m.status)
	}
}
