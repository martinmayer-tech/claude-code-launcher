package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// clockedAt starts a model on a backend with a fixed clock and a window of w
// columns. The waiting badge reads the clock on each draw.
func clockedAt(t *testing.T, b Backend, w int, now time.Time) Model {
	t.Helper()
	noTick(t)
	m := New(b, WithClock(func() time.Time { return now }))
	m = run(m, m.Init())
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
	return next.(Model)
}

// TestReq002WaitTime covers REQ-002: the wait text and the waiting badge.
func TestReq002WaitTime(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	t.Run("WaitText has each unit", func(t *testing.T) {
		cases := []struct {
			name  string
			since time.Time
			want  string
		}{
			{"59 seconds", now.Add(-59 * time.Second), "waiting <1m"},
			{"1 minute", now.Add(-time.Minute), "waiting 1m"},
			{"1 hour", now.Add(-time.Hour), "waiting 1h"},
			{"1 day", now.Add(-24 * time.Hour), "waiting 1d"},
			{"future start", now.Add(time.Minute), "waiting <1m"},
			{"zero start", time.Time{}, "waiting"},
		}
		for _, c := range cases {
			if got := WaitText(c.since, now); got != c.want {
				t.Errorf("%s: WaitText = %q, want %q", c.name, got, c.want)
			}
		}
	})

	t.Run("waiting row shows the minutes", func(t *testing.T) {
		f := newFake()
		f.projects = []Project{{Name: "alpha", Path: "/p/alpha"}}
		f.sessions = []Session{{
			Name:         "w1",
			Repo:         "/p/alpha",
			Status:       "waiting",
			WaitingSince: now.Add(-12 * time.Minute),
		}}
		m := clockedAt(t, f, 100, now)
		if row := rowOf(t, m.text(), "w1"); !strings.Contains(row, "waiting 12m") {
			t.Errorf("w1 row = %q, want waiting 12m", row)
		}
	})
}
