package cli

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points the project store at an empty temporary folder, so no test
// reads the real projects of the person who runs it. A test that needs a
// store swaps projectDataDir itself.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ccl-cli-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	projectDataDir = func() (string, error) { return dir, nil }
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
