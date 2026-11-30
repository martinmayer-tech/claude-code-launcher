package tui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// accentCode, mutedCode, and the badge codes are the fixed 256-colour codes
// that the dark palette writes.
const (
	accentCode    = "38;5;141"
	lightAccent   = "38;5;91"
	mutedCode     = "38;5;244"
	okBadge       = "48;5;78"
	warnBadge     = "48;5;214"
	offBadge      = "48;5;245"
	barBackground = "48;5;236"
)

// coloured builds a sized model with a version and the given options.
func coloured(t *testing.T, b Backend, opts ...Option) Model {
	t.Helper()
	noTick(t)
	m := New(b, append([]Option{WithVersion("1.2.3")}, opts...)...)
	return sizeTo(run(m, m.Init()), 100, 30)
}

// linesOf splits the raw screen into lines.
func linesOf(m Model) []string { return strings.Split(m.View().Content, "\n") }

// lineWith returns the first raw line whose plain text holds s.
func lineWith(t *testing.T, m Model, s string) string {
	t.Helper()
	for _, l := range linesOf(m) {
		if strings.Contains(styleCodes.ReplaceAllString(l, ""), s) {
			return l
		}
	}
	t.Fatalf("no line holds %q:\n%s", s, m.text())
	return ""
}

// statusBackend holds one session of each status.
func statusBackend() *fakeBackend {
	f := newFake()
	f.sessions = []Session{
		{Name: "run", Repo: "/p/alpha", Status: "running"},
		{Name: "wait", Repo: "/p/alpha", Status: "waiting"},
		{Name: "gone", Repo: "/p/alpha", Status: "exited"},
		{Name: "lost", Repo: "/p/alpha", Status: "window-lost"},
	}
	return f
}

func TestReq001ADarkThemeIsTheDefault(t *testing.T) {
	if !New(newFake()).theme.dark {
		t.Error("a new model holds the light theme")
	}
}

func TestReq001ALightBackgroundSwitchesTheTheme(t *testing.T) {
	m := coloured(t, newFake())
	darkFooter := m.footerText()
	next, _ := m.Update(tea.BackgroundColorMsg{Color: color.White})
	m = next.(Model)
	if m.theme.dark {
		t.Fatal("the model keeps the dark theme on a white background")
	}
	if got := m.footerText(); got == darkFooter {
		t.Error("the footer keeps its dark colours")
	}
	if m.theme.tone(pink).Render("x") == newTheme(true, false).tone(pink).Render("x") {
		t.Error("a character keeps its dark colour")
	}
}

func TestReq001ADarkBackgroundKeepsTheDarkTheme(t *testing.T) {
	m := coloured(t, newFake())
	next, _ := m.Update(tea.BackgroundColorMsg{Color: color.Black})
	if !next.(Model).theme.dark {
		t.Error("a black background switched the theme")
	}
}

func TestReq002TheHeaderShowsTheVersionAndTheCounts(t *testing.T) {
	m := coloured(t, newFake())
	first := strings.Split(m.text(), "\n")[0]
	if first != "ccl 1.2.3 · 2 projects · 1 running" {
		t.Errorf("header = %q", first)
	}
}

func TestReq002TheHeaderCountsEmptyLists(t *testing.T) {
	m := coloured(t, &fakeBackend{})
	first := strings.Split(m.text(), "\n")[0]
	if first != "ccl 1.2.3 · 0 projects · 0 running" {
		t.Errorf("header = %q", first)
	}
}

func TestReq002TheHeaderKeepsThePaneGeometry(t *testing.T) {
	m := coloured(t, newFake())
	lines := strings.Split(m.text(), "\n")
	if lines[1] != "" || !strings.HasPrefix(lines[paneTop], "╭") {
		t.Errorf("the first border is not on row %d:\n%s", paneTop, m.text())
	}
}

func TestReq003TheFocusedPaneTakesTheAccentBorder(t *testing.T) {
	m := coloured(t, newFake())
	top := linesOf(m)[paneTop]
	if a, b := strings.Index(top, accentCode), strings.Index(top, mutedCode); a < 0 || b < 0 || a > b {
		t.Errorf("the projects border is not accent then muted: %q", top)
	}
	top = linesOf(press(m, "tab"))[paneTop]
	if a, b := strings.Index(top, accentCode), strings.Index(top, mutedCode); a < 0 || b < 0 || b > a {
		t.Errorf("the detail border is not muted then accent: %q", top)
	}
}

func TestReq003TheSelectedRowIsABarOfTheInnerWidth(t *testing.T) {
	m := coloured(t, newFake())
	lw, _ := m.paneWidths()
	row := m.row(true, "alpha", lw-boxChrome)
	if w := lipgloss.Width(row); w != lw-boxChrome {
		t.Errorf("bar width = %d, want %d", w, lw-boxChrome)
	}
	if !strings.Contains(lineWith(t, m, "> alpha"), barBackground) {
		t.Error("the selected project row has no bar background")
	}
}

func TestReq003TheBarSurvivesTheResetOfAFaceAndABadge(t *testing.T) {
	m := press(coloured(t, newFake()), "tab")
	line := lineWith(t, m, "> ")
	open, _, _ := strings.Cut(m.theme.bar.Render("\x00"), "\x00")
	// The face and the badge each end with a reset, and the bar starts again.
	if got := strings.Count(line, "\x1b[m"+open); got != 2 {
		t.Errorf("%d resets set the bar again, want 2: %q", got, line)
	}
}

func TestReq004EachStatusDrawsAsABadge(t *testing.T) {
	m := coloured(t, statusBackend())
	for _, c := range []struct{ name, word, code string }{
		{"run", " running ", okBadge},
		{"wait", " waiting ", warnBadge},
		{"gone", " exited ", offBadge},
	} {
		line := lineWith(t, m, c.name+" ")
		if i := strings.Index(line, c.code); i < 0 || !strings.Contains(line[i:], c.word) {
			t.Errorf("%s lacks the badge %q on %s: %q", c.name, c.word, c.code, line)
		}
	}
}

func TestReq004AnotherStatusDrawsMuted(t *testing.T) {
	m := coloured(t, statusBackend())
	line := lineWith(t, m, "lost ")
	i := strings.Index(line, " window-lost ")
	if i < 0 {
		t.Fatalf("no badge for window-lost: %q", line)
	}
	if strings.Contains(line[i-12:i], "48;5;") {
		t.Errorf("window-lost draws on a background: %q", line)
	}
}

func TestReq004TheRowKeepsTheNameAndTheStatusWord(t *testing.T) {
	m := coloured(t, statusBackend())
	for _, want := range []string{"run", "running", "wait", "waiting", "gone", "exited"} {
		if !strings.Contains(m.text(), want) {
			t.Errorf("the screen lacks %q", want)
		}
	}
}

func TestReq005TheFooterDrawsKeysInTheAccentColour(t *testing.T) {
	m := coloured(t, newFake())
	footer := m.footerText()
	i := strings.Index(footer, accentCode)
	j := strings.Index(footer, mutedCode)
	if i < 0 || j < 0 || i > j {
		t.Errorf("the footer is not accent keys then muted labels: %q", footer)
	}
}

func TestReq005TheLightFooterTakesTheLightAccent(t *testing.T) {
	m := coloured(t, newFake())
	next, _ := m.Update(tea.BackgroundColorMsg{Color: color.White})
	if !strings.Contains(next.(Model).footerText(), lightAccent) {
		t.Error("the light footer lacks the light accent")
	}
}

func TestReq005TheFooterStillFitsEightyColumns(t *testing.T) {
	m := sizeTo(coloured(t, newFake()), 80, 24)
	if w := lipgloss.Width(m.footerText()); w > 80 {
		t.Errorf("footer width = %d", w)
	}
}

func TestReq006PlainModeDrawsNoColourCode(t *testing.T) {
	m := press(coloured(t, statusBackend(), WithPlain(true)), "tab")
	raw := m.View().Content
	if stripColour(raw) != raw {
		t.Errorf("plain output holds a colour code: %q", raw)
	}
	if !strings.Contains(raw, "\x1b[") {
		t.Error("plain output lost its bold and reverse codes")
	}
}

func TestReq006PlainModeKeepsTheLayout(t *testing.T) {
	plain := press(coloured(t, statusBackend(), WithPlain(true)), "tab")
	full := press(coloured(t, statusBackend()), "tab")
	if plain.text() != full.text() {
		t.Errorf("the layouts differ:\n%s\n---\n%s", plain.text(), full.text())
	}
}

func TestReq006PlainSelectionIsReverseVideo(t *testing.T) {
	m := coloured(t, newFake(), WithPlain(true))
	if !strings.Contains(lineWith(t, m, "> alpha"), "\x1b[1;7m") {
		t.Error("the selected row is not reverse video")
	}
}

func TestReq006NoColorTurnsOnPlainMode(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if !New(newFake()).theme.plain {
		t.Error("NO_COLOR left plain mode off")
	}
	t.Setenv("NO_COLOR", "")
	if New(newFake()).theme.plain {
		t.Error("an empty NO_COLOR turned plain mode on")
	}
}

func TestReq007InitAsksForTheBackgroundColour(t *testing.T) {
	noTick(t)
	want := fmt.Sprintf("%T", tea.RequestBackgroundColor())
	msg := New(newFake()).Init()()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		t.Fatalf("Init returned %T", msg)
	}
	for _, c := range batch {
		if c != nil && fmt.Sprintf("%T", c()) == want {
			return
		}
	}
	t.Error("Init does not ask for the background colour")
}

func TestReq007NoPackageInitQueriesTheTerminal(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		if strings.Contains(string(data), "func init()") {
			t.Errorf("%s holds a package init", f)
		}
	}
}

func TestReq007RunTakesTheVersion(t *testing.T) {
	noTick(t)
	var out strings.Builder
	if err := Run(newFake(), strings.NewReader("q"), &out, false, "1.2.3"); err != nil {
		t.Fatalf("Run: %v", err)
	}
}
