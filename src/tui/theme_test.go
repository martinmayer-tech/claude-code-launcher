package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestReq001TheColourLiteralsLiveInTheThemeFile(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f == "theme.go" || strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "lipgloss.Color(") {
			t.Errorf("%s holds a colour literal", f)
		}
	}
}

func TestReq001EveryToneHasADarkAndALightValue(t *testing.T) {
	for name, tn := range palette() {
		if tn.dark == "" || tn.light == "" {
			t.Errorf("tone %s misses a variant", name)
		}
		if tn.dark == tn.light {
			t.Errorf("tone %s has one value for both variants", name)
		}
	}
}

func TestReq001TheThemeDrawsTheCharacterColoursByVariant(t *testing.T) {
	dark := newTheme(true, false).tone(pink).Render("x")
	light := newTheme(false, false).tone(pink).Render("x")
	if dark == light {
		t.Errorf("pink draws the same in both variants: %q", dark)
	}
	if lipgloss.Width(dark) != 1 || lipgloss.Width(light) != 1 {
		t.Errorf("a tone changed the width")
	}
}
