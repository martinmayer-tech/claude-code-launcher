package lifecycle

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// brewPaths lists where Homebrew installs its binary, in the order to try.
var brewPaths = []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"}

// caskNames lists the Claude Code casks, best first.
var caskNames = []string{"claude-code@latest", "claude-code"}

// Cmd is one process to run. The runner never starts a shell.
type Cmd struct {
	Path string
	Args []string
	// Env holds extra KEY=value pairs added to the current environment.
	Env []string
	// Dir is the working folder. An empty value keeps the current folder.
	Dir string
}

// Runner runs a process and returns its combined output. Tests inject a fake.
type Runner interface {
	Run(ctx context.Context, c Cmd) (string, error)
}

// ExecRunner runs a process in its own process group. When the context ends,
// it stops the whole group.
type ExecRunner struct{}

// Run starts c and waits for it. It returns the combined output even on error.
func (ExecRunner) Run(ctx context.Context, c Cmd) (string, error) {
	cmd := exec.CommandContext(ctx, c.Path, c.Args...)
	cmd.Env = append(os.Environ(), c.Env...)
	cmd.Dir = c.Dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 2 * time.Second
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return buf.String(), err
}

// findBrew returns the first Homebrew binary that exists, or an empty string.
func findBrew(exists func(string) bool) string {
	for _, p := range brewPaths {
		if exists(p) {
			return p
		}
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// pickCask returns the first Claude cask that the list holds as an exact line.
func pickCask(list string) string {
	lines := map[string]bool{}
	for _, l := range strings.Split(list, "\n") {
		lines[strings.TrimSpace(l)] = true
	}
	for _, name := range caskNames {
		if lines[name] {
			return name
		}
	}
	return ""
}
