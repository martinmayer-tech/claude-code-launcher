package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// TestReq001GuardRefusesADataFolderOutsideTheTempHome checks that the guard
// fails closed when the ccl data folder resolves outside the temporary home.
func TestReq001GuardRefusesADataFolderOutsideTheTempHome(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	err := checkDataDirInside(root)
	if err == nil {
		t.Fatal("guard passed a data folder outside the temporary home")
	}
	want, derr := registry.DefaultDir()
	if derr != nil {
		t.Fatal(derr)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not name %q", err, want)
	}
}

// TestReq001GuardAcceptsADataFolderInsideTheTempHome checks that the guard
// passes when the ccl data folder lies inside the temporary home.
func TestReq001GuardAcceptsADataFolderInsideTheTempHome(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	if err := checkDataDirInside(root); err != nil {
		t.Fatalf("guard refused a data folder inside the temporary home: %v", err)
	}
}

// TestMain points HOME and CLAUDE_CONFIG_DIR at a temporary folder, so no test
// reads or writes the real ccl data of the person who runs it. It also points
// the project store at an empty folder in that home. A test that needs a
// store swaps projectDataDir itself.
func TestMain(m *testing.M) {
	os.Exit(runInTempHome(m))
}

func runInTempHome(m *testing.M) int {
	root, err := os.MkdirTemp("", "ccl-cli-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(root) }()
	if err := os.Setenv("HOME", root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, "claude")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := checkDataDirInside(root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	dir, err := os.MkdirTemp(root, "projects-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	projectDataDir = func() (string, error) { return dir, nil }
	return m.Run()
}

// checkDataDirInside returns an error that names the ccl data folder when it
// does not lie strictly inside root.
func checkDataDirInside(root string) error {
	dir, err := registry.DefaultDir()
	if err != nil {
		return err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absRoot, absDir)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("ccl data folder %s is outside the temporary home %s", absDir, absRoot)
	}
	return nil
}
