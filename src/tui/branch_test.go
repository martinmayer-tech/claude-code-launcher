package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// recordGit swaps the git timer for a command that records its interval.
func recordGit(t *testing.T) *[]time.Duration {
	t.Helper()
	var got []time.Duration
	old := scheduleGit
	scheduleGit = func(d time.Duration) tea.Cmd {
		return func() tea.Msg {
			got = append(got, d)
			return nil
		}
	}
	t.Cleanup(func() { scheduleGit = old })
	return &got
}

// plainRow returns the unstyled left-pane line that holds name.
func plainRow(t *testing.T, m Model, name string) string {
	t.Helper()
	lines, _ := m.leftContent()
	for _, l := range lines {
		if p := plainText(l); strings.Contains(p, name) {
			return p
		}
	}
	t.Fatalf("no project row for %q", name)
	return ""
}

func TestReq002RowShowsTheBranchAndDirtyMark(t *testing.T) {
	f := newFake()
	f.git = map[string]GitState{"/p/alpha": {Branch: "main", Dirty: true}}
	m := sizedAt(t, f, 100)
	if row := plainRow(t, m, "alpha"); !strings.Contains(row, "alpha main *") {
		t.Errorf("alpha row = %q, want the branch and the dirty mark", row)
	}
	if row := plainRow(t, m, "beta"); strings.Contains(row, "main") || strings.Contains(row, "*") {
		t.Errorf("beta row = %q, want no branch", row)
	}
}

func TestReq002CleanBranchHasNoMark(t *testing.T) {
	f := newFake()
	f.git = map[string]GitState{"/p/alpha": {Branch: "main"}}
	m := sizedAt(t, f, 100)
	if row := plainRow(t, m, "alpha"); !strings.Contains(row, "alpha main") || strings.Contains(row, "*") {
		t.Errorf("alpha row = %q, want the branch and no dirty mark", row)
	}
}

func TestReq002ABranchChangeShowsAfterTheGitTimer(t *testing.T) {
	f := newFake()
	f.git = map[string]GitState{"/p/alpha": {Branch: "main"}}
	m := sizedAt(t, f, 100)

	f.git = map[string]GitState{"/p/alpha": {Branch: "feature-x"}}
	next, cmd := m.Update(gitTickMsg{})
	m = run(next.(Model), cmd)
	if row := plainRow(t, m, "alpha"); !strings.Contains(row, "feature-x") || strings.Contains(row, "main") {
		t.Errorf("alpha row = %q, want the new branch feature-x", row)
	}
}

func TestReq002TheGitReadRunsInACommand(t *testing.T) {
	noTick(t)
	f := newFake()
	m := New(f)

	next, cmd := m.Update(loadedMsg{projects: f.projects, sessions: f.sessions})
	if n := f.count("git"); n != 0 {
		t.Fatalf("Update read git %d times after a load, want 0", n)
	}
	m = run(next.(Model), cmd)
	if n := f.count("git"); n != 1 {
		t.Errorf("the load command read git %d times, want 1", n)
	}

	next, cmd = m.Update(gitTickMsg{})
	if n := f.count("git"); n != 1 {
		t.Fatalf("Update read git %d times on a tick, want 1 from the load", n)
	}
	run(next.(Model), cmd)
	if n := f.count("git"); n != 2 {
		t.Errorf("the tick command read git %d times in total, want 2", n)
	}
}

func TestReq002GitTimerRunsEveryTenSeconds(t *testing.T) {
	noTick(t)
	got := recordGit(t)
	m := New(newFake())
	m = run(m, m.Init())
	if GitInterval != 10*time.Second {
		t.Errorf("GitInterval = %v, want 10s", GitInterval)
	}
	if len(*got) != 1 || (*got)[0] != 10*time.Second {
		t.Errorf("git timers scheduled by Init = %v, want one 10s", *got)
	}

	*got = nil
	next, cmd := m.Update(gitTickMsg{})
	run(next.(Model), cmd)
	if len(*got) != 1 || (*got)[0] != 10*time.Second {
		t.Errorf("git timers scheduled by a tick = %v, want one 10s", *got)
	}
}

func TestReq002LongBranchShortensWithEllipsis(t *testing.T) {
	const branch = "feature/a-branch-name-far-too-long-for-the-pane"
	f := newFake()
	f.git = map[string]GitState{"/p/alpha": {Branch: branch}}
	m := sizedAt(t, f, 100)

	row := plainRow(t, m, "alpha")
	lw, _ := m.paneWidths()
	if inner := lw - boxChrome; lipgloss.Width(row) > inner {
		t.Errorf("alpha row is %d columns, the pane holds %d: %q", lipgloss.Width(row), inner, row)
	}
	if !strings.Contains(row, "alpha") {
		t.Errorf("alpha row = %q, want the name kept", row)
	}
	if !strings.Contains(row, "feature/") || !strings.Contains(row, "…") {
		t.Errorf("alpha row = %q, want the start of the branch and an ellipsis", row)
	}
	if strings.Contains(row, branch) {
		t.Errorf("alpha row = %q, want the full branch cut", row)
	}
}

func TestReq002WideEmojiBranchStaysWithinThePane(t *testing.T) {
	f := newFake()
	f.git = map[string]GitState{"/p/alpha": {Branch: "x-" + strings.Repeat("❤️", 60), Dirty: true}}
	m := sizedAt(t, f, 100)

	lw, _ := m.paneWidths()
	inner := lw - boxChrome
	lines, _ := m.leftContent()
	for _, l := range lines {
		p := plainText(l)
		if !strings.Contains(p, "alpha") {
			continue
		}
		if strings.Contains(l, "\n") || lipgloss.Width(l) > inner {
			t.Errorf("alpha row is %d columns, the pane holds %d: %q", lipgloss.Width(l), inner, p)
		}
		if !strings.Contains(p, "…") {
			t.Errorf("alpha row = %q, want an ellipsis", p)
		}
		return
	}
	t.Fatalf("no project row for alpha")
}

func TestReq002BranchIsDim(t *testing.T) {
	f := newFake()
	f.git = map[string]GitState{"/p/alpha": {Branch: "main"}}
	m := sizedAt(t, f, 100)
	lines, _ := m.leftContent()
	for _, l := range lines {
		if strings.Contains(plainText(l), "alpha") {
			if !strings.Contains(l, m.theme.dim.Render("main")) {
				t.Errorf("alpha row = %q, want the branch in the dim style", l)
			}
			return
		}
	}
	t.Fatalf("no project row for alpha")
}
