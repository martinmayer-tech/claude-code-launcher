package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// cclFolder matches the ccl config folder: a quoted ".ccl" or a path piece such as "/.ccl".
var cclFolder = regexp.MustCompile(`"\.ccl"|/\.ccl\b`)

func TestReq003NoShippedCodeNamesTheCclFolder(t *testing.T) {
	var hits []string
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if cclFolder.Match(b) {
			hits = append(hits, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("files name the .ccl folder: %v", hits)
	}
}
