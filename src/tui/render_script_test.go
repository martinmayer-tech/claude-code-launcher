package tui

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// standInFreeze records its arguments, reads stdin as freeze does, and writes
// the output file. A capture that holds FAIL fails, and EMPTY writes nothing.
const standInFreeze = `#!/bin/bash
echo "$*" >> "$FREEZE_LOG"
cat > /dev/null
in="$1"
while [ $# -gt 1 ]; do
  if [ "$1" = "--output" ]; then out="$2"; fi
  shift
done
if grep -q FAIL "$in"; then echo "stand-in: bad frame"; exit 1; fi
if grep -q EMPTY "$in"; then exit 0; fi
echo png > "$out"
`

type renderRun struct {
	script, home, bin, in, out, log string
}

func newRenderRun(t *testing.T, captures map[string]string) *renderRun {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "render-tui-images.sh"))
	if err != nil {
		t.Fatal(err)
	}
	r := &renderRun{script: script, home: t.TempDir(), bin: t.TempDir(), in: t.TempDir()}
	r.out = filepath.Join(t.TempDir(), "new", "images")
	r.log = filepath.Join(t.TempDir(), "freeze.log")
	for name, body := range captures {
		if err := os.WriteFile(filepath.Join(r.in, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func addStandIn(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // the stand-in must be executable
	if err := os.WriteFile(filepath.Join(dir, "freeze"), []byte(standInFreeze), 0o700); err != nil {
		t.Fatal(err)
	}
}

// run starts the script with a stdin that never closes.
func (r *renderRun) run(t *testing.T, args ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/bash", append([]string{r.script}, args...)...)
	cmd.Env = []string{"HOME=" + r.home, "PATH=" + r.bin + ":/usr/bin:/bin", "FREEZE_LOG=" + r.log}
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = read.Close(), write.Close() }()
	cmd.Stdin = read
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("the script waited too long: %s", out)
	}
	if err == nil {
		return string(out), 0
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatal(err)
	}
	return string(out), ee.ExitCode()
}

func (r *renderRun) calls(t *testing.T) map[string]string {
	t.Helper()
	body, err := os.ReadFile(r.log)
	if err != nil {
		t.Fatal(err)
	}
	calls := map[string]string{}
	for line := range strings.Lines(string(body)) {
		first, _, _ := strings.Cut(line, ".ansi ")
		calls[filepath.Base(first)] = line
	}
	return calls
}

func TestReq001RenderScriptRendersEveryCapture(t *testing.T) {
	r := newRenderRun(t, map[string]string{
		"dark-help.ansi": "a", "light-help.ansi": "b", "after-light-past.ansi": "c",
		"after-lists.ansi": "d", "two words.ansi": "e", "notes.txt": "f",
	})
	addStandIn(t, r.bin)
	out, code := r.run(t, r.in, r.out)
	if code != 0 {
		t.Fatalf("code %d, output %q", code, out)
	}
	calls := r.calls(t)
	if len(calls) != 5 {
		t.Fatalf("calls %v", calls)
	}
	for name, line := range calls {
		if _, err := os.Stat(filepath.Join(r.out, name+".png")); err != nil {
			t.Error(err)
		}
		if !strings.Contains(line, "--width 900 --height 560") {
			t.Errorf("%s has no size: %s", name, line)
		}
		light := name == "light-help" || name == "after-light-past"
		if got := strings.Contains(line, "--theme github --background #ffffff"); got != light {
			t.Errorf("%s light flags %v: %s", name, got, line)
		}
	}
}

func TestReq001RenderScriptFindsFreezeUnderHome(t *testing.T) {
	r := newRenderRun(t, map[string]string{"a.ansi": "a"})
	addStandIn(t, filepath.Join(r.home, "go", "bin"))
	if out, code := r.run(t, r.in, r.out); code != 0 {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestReq001RenderScriptNamesAFailure(t *testing.T) {
	for name, c := range map[string]struct {
		captures map[string]string
		noFreeze bool
		args     func(*renderRun) []string
		code     int
		want     string
	}{
		"no arguments":    {args: func(*renderRun) []string { return nil }, code: 2, want: "Usage:"},
		"no input folder": {args: func(r *renderRun) []string { return []string{r.in + "/none", r.out} }, code: 1, want: "no folder"},
		"no capture":      {code: 1, want: "no .ansi file"},
		"no freeze":       {captures: map[string]string{"a.ansi": "a"}, noFreeze: true, code: 1, want: "found no freeze"},
		"render fails":    {captures: map[string]string{"bad.ansi": "FAIL"}, code: 1, want: "bad.ansi"},
		"no image":        {captures: map[string]string{"hollow.ansi": "EMPTY"}, code: 1, want: "hollow.ansi"},
		"help":            {args: func(*renderRun) []string { return []string{"--help"} }, code: 0, want: "boxes"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRenderRun(t, c.captures)
			if !c.noFreeze {
				addStandIn(t, r.bin)
			}
			args := []string{r.in, r.out}
			if c.args != nil {
				args = c.args(r)
			}
			out, code := r.run(t, args...)
			if code != c.code || !strings.Contains(out, c.want) {
				t.Fatalf("code %d, output %q", code, out)
			}
		})
	}
}

// TestReq001RenderScriptRendersTheFullCaptureSet runs the real freeze on every
// state of the capture test. It skips on a machine without freeze, such as CI.
func TestReq001RenderScriptRendersTheFullCaptureSet(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	freeze, err := exec.LookPath("freeze")
	if err != nil {
		freeze = filepath.Join(home, "go", "bin", "freeze")
	}
	if _, err := os.Stat(freeze); err != nil {
		t.Skip("freeze is not installed")
	}
	if testing.Short() {
		t.Skip("the real render takes several seconds")
	}
	captures := map[string]string{}
	for name, m := range captureStates(t) {
		captures["after-"+name+".ansi"] = frameText(m)
	}
	r := newRenderRun(t, captures)
	if err := os.Symlink(freeze, filepath.Join(r.bin, "freeze")); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	cmd := exec.Command("/bin/bash", r.script, r.in, r.out)
	cmd.Env = []string{"HOME=" + r.home, "PATH=" + r.bin + ":/usr/bin:/bin"}
	out, err := cmd.CombinedOutput()
	took := time.Since(start)
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	images, err := filepath.Glob(filepath.Join(r.out, "*.png"))
	if err != nil || len(images) != len(captures) {
		t.Fatalf("%d images for %d captures: %v", len(images), len(captures), err)
	}
	t.Logf("%d captures in %s", len(captures), took)
	if took >= 30*time.Second {
		t.Errorf("%d captures took %s", len(captures), took)
	}
}
