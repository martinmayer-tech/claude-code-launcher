package cli

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

const (
	pbcopyPath  = "/usr/bin/pbcopy"
	pbpastePath = "/usr/bin/pbpaste"
)

// clipboardRun runs one clipboard binary with stdin and returns its stdout.
// It is a variable so tests never touch the real clipboard.
var clipboardRun = runClipboard

// runClipboard runs bin with no shell and no argument.
func runClipboard(bin string, stdin []byte) ([]byte, error) {
	cmd := exec.Command(bin)
	cmd.Stdin = bytes.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(errOut.String()))
	}
	return out.Bytes(), nil
}

// Copy writes text to the macOS clipboard with pbcopy. The text goes on
// stdin, so it never reaches a command line.
func (tuiBackend) Copy(text string) error {
	if _, err := clipboardRun(pbcopyPath, []byte(text)); err != nil {
		return fmt.Errorf("pbcopy: %w", err)
	}
	return nil
}

// Paste reads the macOS clipboard with pbpaste.
func (tuiBackend) Paste() (string, error) {
	out, err := clipboardRun(pbpastePath, nil)
	if err != nil {
		return "", fmt.Errorf("pbpaste: %w", err)
	}
	return string(out), nil
}
