package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReq003BackendDefaultNameMatchesProjectAdd(t *testing.T) {
	e := newProjectEnv(t, "")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"~/d/ravintio/zero":                      "ravintio-zero",
		"~/d/ravintio/zero/":                     "ravintio-zero",
		filepath.Join(e.home, "d", "solo"):       "solo",
		filepath.Join(e.home, "other", "my app"): "my app",
		".":                                      filepath.Base(cwd),
		"/":                                      "",
	} {
		got, err := tuiBackend{}.DefaultName(path)
		if err != nil || got != want {
			t.Errorf("DefaultName(%q) = %q, %v, want %q", path, got, err, want)
		}
	}
}

func TestReq003BackendDefaultNameReportsABadRootFile(t *testing.T) {
	e := newProjectEnv(t, "")
	if err := os.WriteFile(filepath.Join(e.data, "root"), []byte("code\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := (tuiBackend{}).DefaultName("~/d/a/b"); err == nil || got != "" {
		t.Errorf("DefaultName = %q, %v", got, err)
	}
}
