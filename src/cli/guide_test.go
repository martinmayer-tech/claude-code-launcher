package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readGuide(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "docs", "user-guide.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestReq005GuideHasTheThreeSections(t *testing.T) {
	g := readGuide(t)
	for _, h := range []string{"## Security model", "## Lid closed on battery", "## Recovery"} {
		if !strings.Contains(g, "\n"+h+"\n") {
			t.Errorf("guide lacks the heading %q", h)
		}
	}
}

func TestReq005GuideNamesTheCommands(t *testing.T) {
	g := readGuide(t)
	for _, w := range []string{"ccl install", "ccl uninstall", "ccl doctor", "CCL_SIGN_ID", "caffeinate"} {
		if !strings.Contains(g, w) {
			t.Errorf("guide lacks %q", w)
		}
	}
}

func TestReq005GuideCoversEveryDoctorCheck(t *testing.T) {
	g := readGuide(t)
	for name := range checks {
		if !strings.Contains(g, "`"+name+"`") {
			t.Errorf("guide lacks the check %q", name)
		}
	}
}
