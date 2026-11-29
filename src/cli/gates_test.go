package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// script runs a gate script from the repo's scripts folder.
func script(t *testing.T, stdin string, name string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join("..", "..", "scripts", name)}, args...)...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		ok := errors.As(err, &ee)
		if !ok {
			t.Fatalf("%s: %v", name, err)
		}
		code = ee.ExitCode()
	}
	return string(out), code
}

func TestReq004CoverageGateFailsBelowThreshold(t *testing.T) {
	out, code := script(t, "x.go:3:\tf\t100.0%\ntotal:\t(statements)\t79.9%\n", "coverage-gate.sh", "80")
	if code != 1 || !strings.Contains(out, "79.9") {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestReq004CoverageGatePassesAtThreshold(t *testing.T) {
	out, code := script(t, "total:\t(statements)\t80.0%\n", "coverage-gate.sh", "80")
	if code != 0 {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestReq004CoverageGateRejectsMissingTotal(t *testing.T) {
	out, code := script(t, "nothing here\n", "coverage-gate.sh", "80")
	if code != 1 || !strings.Contains(out, "total") {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func fileGateDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func needTool(t *testing.T, tool string) {
	t.Helper()
	if _, err := exec.LookPath(tool); err != nil {
		t.Skipf("%s is not installed", tool)
	}
}

const goodPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>Label</key><string>x</string></dict></plist>
`

func TestReq004FileGatesPassWithNoFiles(t *testing.T) {
	if out, code := script(t, "", "file-gates.sh", t.TempDir()); code != 0 {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestReq004FileGatesNameBadPlist(t *testing.T) {
	needTool(t, "plutil")
	dir := fileGateDir(t, map[string]string{"good.plist": goodPlist, "bad.plist": "<plist><dict>"})
	out, code := script(t, "", "file-gates.sh", dir)
	if code != 1 || !strings.Contains(out, "bad.plist") || strings.Contains(out, "good.plist: FAIL") {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestReq004FileGatesNameBadAppleScript(t *testing.T) {
	needTool(t, "osacompile")
	dir := fileGateDir(t, map[string]string{"good.applescript": "return 1\n", "bad.applescript": "tell application\n"})
	out, code := script(t, "", "file-gates.sh", dir)
	if code != 1 || !strings.Contains(out, "bad.applescript") {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestReq004FileGatesPassGoodFiles(t *testing.T) {
	needTool(t, "plutil")
	needTool(t, "osacompile")
	dir := fileGateDir(t, map[string]string{"good.plist": goodPlist, "good.applescript": "return 1\n"})
	if out, code := script(t, "", "file-gates.sh", dir); code != 0 {
		t.Fatalf("code %d, output %q", code, out)
	}
}

// approvedModules are the only direct requires that go.mod may hold
// (ADR-0000028, moved to the v2 paths by ADR-0000034). go-runewidth joins them because a width test imports it. It
// already linked as an indirect module (ADR-0000029). Every other require line
// must end in // indirect.
var approvedModules = []string{
	"charm.land/bubbles/v2",
	"charm.land/bubbletea/v2",
	"charm.land/lipgloss/v2",
	"github.com/mattn/go-runewidth",
}

func TestReq004GoModDirectRequiresAreApproved(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(body), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || !strings.Contains(f[0], ".") || strings.HasSuffix(line, "// indirect") {
			continue
		}
		if !slices.Contains(approvedModules, f[0]) {
			t.Errorf("go.mod requires %s directly. ADR-0000028 and ADR-0000029 approve only %v", f[0], approvedModules)
		}
	}
}
