package sessions

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// Process is one process on a tty.
type Process struct {
	PID     int
	Command string
}

// Processes reports the processes on a tty.
type Processes interface {
	// OnTTY lists the processes whose controlling tty is tty. A tty with no
	// process gives an empty list and no error.
	OnTTY(tty string) ([]Process, error)
}

// Signaler sends SIGTERM to a process.
type Signaler interface {
	Term(pid int) error
}

// Clock tells the time and waits. Tests inject one that never waits.
type Clock interface {
	Now() time.Time
	Sleep(d time.Duration)
}

// psProcesses runs ps. A test replaces run.
type psProcesses struct {
	run func(name string, args ...string) ([]byte, error)
}

// NewProcesses returns a Processes that runs `ps -t {tty} -o pid=,command=`.
func NewProcesses() Processes {
	return psProcesses{run: func(name string, args ...string) ([]byte, error) {
		return exec.Command(name, args...).Output()
	}}
}

func (p psProcesses) OnTTY(tty string) ([]Process, error) {
	name := strings.TrimPrefix(tty, "/dev/")
	if name == "" || strings.HasPrefix(name, "-") {
		return nil, fmt.Errorf("invalid tty %q", tty)
	}
	out, err := p.run("ps", "-t", name, "-o", "pid=,command=")
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, nil // ps exits 1 when the tty has no process or does not exist
		}
		return nil, fmt.Errorf("list processes on %s: %w", tty, err)
	}
	return parsePS(out), nil
}

// parsePS reads `pid command` lines and skips any line that holds no pid.
func parsePS(out []byte) []Process {
	var procs []Process
	for _, line := range strings.Split(string(out), "\n") {
		pid, cmd, ok := strings.Cut(strings.TrimSpace(line), " ")
		n, err := strconv.Atoi(pid)
		if !ok || err != nil {
			continue
		}
		procs = append(procs, Process{PID: n, Command: strings.TrimSpace(cmd)})
	}
	return procs
}

// OSSignaler sends a real SIGTERM.
type OSSignaler struct{}

// Term sends SIGTERM to pid. It refuses a pid of 1 or less, which would reach
// every process or the init process.
func (OSSignaler) Term(pid int) error {
	if pid <= 1 {
		return fmt.Errorf("refusing to signal pid %d", pid)
	}
	return syscall.Kill(pid, syscall.SIGTERM)
}

// realClock uses the system clock.
type realClock struct{}

func (realClock) Now() time.Time        { return time.Now() }
func (realClock) Sleep(d time.Duration) { time.Sleep(d) }

// shells are the programs that a Terminal tab runs around claude.
var shells = map[string]bool{"login": true, "zsh": true, "bash": true, "sh": true, "dash": true, "fish": true, "ksh": true, "tcsh": true}

// isShell reports whether a command line runs a login program or a shell.
func isShell(command string) bool {
	tokens := strings.Fields(command)
	if len(tokens) == 0 {
		return false
	}
	return shells[strings.TrimPrefix(filepath.Base(tokens[0]), "-")]
}

// isClaude reports whether tokens run the claude program. The first word must
// name claude, or node must run a claude-code script. A path that only
// contains the word claude does not count.
func isClaude(tokens []string) bool {
	if len(tokens) == 0 {
		return false
	}
	switch filepath.Base(tokens[0]) {
	case "claude":
		return true
	case "node":
		return len(tokens) > 1 && strings.Contains(tokens[1], "claude-code")
	}
	return false
}

// namesSession reports whether a command line runs claude on the session id.
func namesSession(command, id string) bool {
	tokens := strings.Fields(command)
	if !isClaude(tokens) {
		return false
	}
	for i, tok := range tokens {
		switch {
		case tok == "--resume="+id || tok == "--session-id="+id:
			return true
		case tok == id && i > 0:
			switch tokens[i-1] {
			case "--resume", "-r", "--session-id":
				return true
			}
		}
	}
	return false
}

// windowSource adapts a terminal Lister to the registry's WindowLister.
type windowSource struct{ lister terminal.Lister }

// WindowSource returns the registry.WindowLister that reads windows from l.
func WindowSource(l terminal.Lister) registry.WindowLister { return windowSource{l} }

func (w windowSource) Windows() ([]registry.Window, error) {
	list, err := w.lister.List(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]registry.Window, 0, len(list))
	for _, win := range list {
		out = append(out, registry.Window{ID: win.ID, Title: win.Title, TTY: win.TTY})
	}
	return out, nil
}
