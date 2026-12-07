package cli

import (
	"errors"
	"strings"
	"testing"
)

// stubClipboard swaps the process runner and records each call.
func stubClipboard(t *testing.T, out string, err error) *[]string {
	t.Helper()
	var calls []string
	old := clipboardRun
	clipboardRun = func(bin string, stdin []byte) ([]byte, error) {
		calls = append(calls, bin+"|"+string(stdin))
		return []byte(out), err
	}
	t.Cleanup(func() { clipboardRun = old })
	return &calls
}

func TestReq003CopyPipesTheTextToPbcopy(t *testing.T) {
	calls := stubClipboard(t, "", nil)
	if err := (tuiBackend{}).Copy("abc"); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || (*calls)[0] != "/usr/bin/pbcopy|abc" {
		t.Fatalf("calls = %v", *calls)
	}
}

func TestReq003PasteReturnsThePbpasteOutput(t *testing.T) {
	calls := stubClipboard(t, "xyz", nil)
	got, err := (tuiBackend{}).Paste()
	if err != nil || got != "xyz" {
		t.Fatalf("Paste() = %q, %v", got, err)
	}
	if (*calls)[0] != "/usr/bin/pbpaste|" {
		t.Fatalf("calls = %v", *calls)
	}
}

func TestReq003AFailedBinaryReturnsAnErrorThatNamesIt(t *testing.T) {
	stubClipboard(t, "boom", errors.New("exit status 1"))
	if err := (tuiBackend{}).Copy("a"); err == nil || !strings.Contains(err.Error(), "pbcopy") {
		t.Fatalf("Copy error = %v", err)
	}
	if _, err := (tuiBackend{}).Paste(); err == nil || !strings.Contains(err.Error(), "pbpaste") {
		t.Fatalf("Paste error = %v", err)
	}
}

func TestReq003TheRealRunnerReportsAMissingBinary(t *testing.T) {
	if _, err := runClipboard("/nonexistent/pbcopy", []byte("a")); err == nil {
		t.Fatal("want an error for a missing binary")
	}
}
