package cli

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// script(1) gives the gate a pseudo-terminal as standard input. Its flags
// differ on Linux, and CI runs on macOS.
func TestReq001CoverageGateRefusesATerminal(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("needs the macOS script command")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	gate := filepath.Join("..", "..", "scripts", "coverage-gate.sh")
	cmd := exec.CommandContext(ctx, "script", "-q", "/dev/null", "bash", gate)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("the gate waited on the terminal, output %q", out)
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 2 {
		t.Fatalf("want exit 2, got %v, output %q", err, out)
	}
	want := "go test -coverprofile=cover.out ./... && go tool cover -func=cover.out | scripts/coverage-gate.sh"
	if !strings.Contains(string(out), want) {
		t.Fatalf("output %q does not name the full command", out)
	}
}
