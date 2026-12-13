package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// hasListRow reports whether one line of list holds exactly these fields.
func hasListRow(list string, fields ...string) bool {
	for _, line := range strings.Split(list, "\n") {
		if slices.Equal(strings.Fields(line), fields) {
			return true
		}
	}
	return false
}

// gitRepo makes a folder that holds .git under root and returns its path.
func gitRepo(t *testing.T, root, name string) string {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(p, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}
