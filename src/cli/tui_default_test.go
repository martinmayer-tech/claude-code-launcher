package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestReq003BackendDefaultNameMatchesProjectAdd(t *testing.T) {
	e, paths := rootEnv(t, "d/ravintio/zero")
	b := tuiBackend{}
	for _, typed := range []string{paths[0], "~/d/ravintio/zero", "~/d/ravintio/zero/"} {
		if got := b.DefaultName(typed); got != "ravintio-zero" {
			t.Errorf("DefaultName(%q) = %q", typed, got)
		}
	}
	out, errOut, code := run("project", "add", "~/d/ravintio/zero")
	if code != 0 || !strings.Contains(out, "Added project "+b.DefaultName(paths[0])+" ") {
		t.Errorf("home %s: code %d, out %q, stderr %q", e.home, code, out, errOut)
	}
}

func TestReq003BackendDefaultNameIsEmptyWithNoFolderName(t *testing.T) {
	newProjectEnv(t, "")
	for _, typed := range []string{"", string(filepath.Separator)} {
		if got := (tuiBackend{}).DefaultName(typed); got != "" {
			t.Errorf("DefaultName(%q) = %q, want empty", typed, got)
		}
	}
}
