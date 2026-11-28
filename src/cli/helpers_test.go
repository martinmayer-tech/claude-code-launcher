package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// gitRepo makes a folder that holds .git under root and returns its path.
func gitRepo(t *testing.T, root, name string) string {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(p, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}
