package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// reposTrace matches text that treats the removed repos component as present.
var reposTrace = regexp.MustCompile("(?m)^\\| repos \\||cli --> repos|`repos` component|`repos` API|repos\\.Resolve|src/repos/|old-repo-config|ccl doctor. reports")

func TestReq003LivingDocsDoNotDescribeTheReposComponent(t *testing.T) {
	var files []string
	for _, pattern := range []string{
		"../../docs/*.md",
		"../*/component.yml",
		"../*/docs/*.md",
	} {
		m, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	if len(files) == 0 {
		t.Fatal("no docs found")
	}
	var hits []string
	for _, f := range files {
		if filepath.Base(f) == "decisions-index.md" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if reposTrace.Match(b) {
			hits = append(hits, f)
		}
	}
	if len(hits) != 0 {
		t.Fatalf("docs still describe the repos component: %v", hits)
	}
}
