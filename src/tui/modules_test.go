package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v1Paths are the module paths that the v2 port replaced.
var v1Paths = []string{
	"github.com/charmbracelet/bubbletea",
	"github.com/charmbracelet/lipgloss",
	"github.com/charmbracelet/bubbles",
}

func TestReq001NoV1ModuleInGoMod(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range v1Paths {
		if strings.Contains(string(data), path) {
			t.Errorf("go.mod still names %s", path)
		}
	}
}

func TestReq001NoV1ImportInTheSource(t *testing.T) {
	root := filepath.Join("..", "..", "src")
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".go" || filepath.Base(path) == "modules_test.go" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, v1 := range v1Paths {
			if strings.Contains(string(data), `"`+v1) {
				t.Errorf("%s imports %s", path, v1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
