package tui

import (
	"strings"
	"testing"
)

func waitingFake() *fakeBackend {
	f := newFake()
	f.projects = []Project{{Name: "alpha", Path: "/p/alpha"}, {Name: "beta", Path: "/p/beta"}}
	f.sessions = []Session{
		{Name: "a1", Repo: "/p/alpha", Status: "waiting"},
		{Name: "a2", Repo: "/p/alpha", Status: "waiting"},
		{Name: "a3", Repo: "/p/alpha", Status: "running"},
		{Name: "b1", Repo: "/p/beta", Status: "waiting"},
	}
	return f
}

func rowOf(t *testing.T, screen, name string) string {
	t.Helper()
	for _, line := range strings.Split(screen, "\n") {
		if strings.Contains(line, "> "+name+" ") || strings.Contains(line, "  "+name+" ") {
			return line
		}
	}
	t.Fatalf("no row for %q in:\n%s", name, screen)
	return ""
}

func TestReq003RowShowsTheMarkerAndCount(t *testing.T) {
	for _, w := range []int{100, 60} {
		m := sizedAt(t, waitingFake(), w)
		text := m.text()
		if row := rowOf(t, text, "alpha"); !strings.Contains(row, "! 2") {
			t.Errorf("width %d: alpha row = %q, want ! 2", w, row)
		}
		if row := rowOf(t, text, "beta"); !strings.Contains(row, "! 1") {
			t.Errorf("width %d: beta row = %q, want ! 1", w, row)
		}
	}
}

func TestReq003FooterShowsTheTotal(t *testing.T) {
	m := sizedAt(t, waitingFake(), 100)
	if foot := plainText(m.footerText()); !strings.Contains(foot, "3 waiting") {
		t.Errorf("footer = %q, want 3 waiting", foot)
	}
	narrow := sizedAt(t, waitingFake(), 50)
	if foot := plainText(narrow.footerText()); !strings.Contains(foot, "3 waiting") || !strings.Contains(foot, "quit") {
		t.Errorf("narrow footer = %q, want the total and quit", foot)
	}
}

func TestReq003NoWaitingSessionShowsNothing(t *testing.T) {
	f := newFake()
	f.sessions = []Session{{Name: "s1", Repo: "/p/alpha", Status: "running"}}
	m := sizedAt(t, f, 100)
	if strings.Contains(m.text(), "!") {
		t.Errorf("a screen with no waiting session holds a marker:\n%s", m.text())
	}
	if strings.Contains(plainText(m.footerText()), "waiting") {
		t.Errorf("footer = %q", plainText(m.footerText()))
	}
}

// plainText strips the colour codes of a drawn line.
func plainText(s string) string { return styleCodes.ReplaceAllString(s, "") }
