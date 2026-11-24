package resume

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Processes reports the command lines of running processes.
type Processes interface {
	// All lists the command line of every process.
	All() ([]string, error)
	// OnTTY lists the command lines of the processes on one tty.
	OnTTY(tty string) ([]string, error)
}

// psProcesses runs ps. A test replaces run.
type psProcesses struct {
	run func(name string, args ...string) ([]byte, error)
}

// NewProcesses returns a Processes that runs ps.
func NewProcesses() Processes {
	return psProcesses{run: func(name string, args ...string) ([]byte, error) {
		return exec.Command(name, args...).Output()
	}}
}

func (p psProcesses) All() ([]string, error) {
	out, err := p.run("ps", "-axo", "command=")
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	return lines(out), nil
}

func (p psProcesses) OnTTY(tty string) ([]string, error) {
	name := strings.TrimPrefix(tty, "/dev/")
	if name == "" || strings.HasPrefix(name, "-") {
		return nil, fmt.Errorf("invalid tty %q", tty)
	}
	out, err := p.run("ps", "-t", name, "-o", "command=")
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, nil // ps exits 1 when the tty has no process or does not exist
		}
		return nil, fmt.Errorf("list processes on %s: %w", tty, err)
	}
	return lines(out), nil
}

func lines(out []byte) []string {
	var cmds []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			cmds = append(cmds, l)
		}
	}
	return cmds
}

// isClaude reports whether a command line runs the claude program. The first
// word must name claude, or node must run a claude-code script. A path that
// only contains the word claude does not count.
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

// mentionsSession reports whether tokens run claude on the session id.
func mentionsSession(tokens []string, id string) bool {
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

// anyClaude reports whether any command line runs claude.
func anyClaude(cmds []string) bool {
	for _, c := range cmds {
		if isClaude(strings.Fields(c)) {
			return true
		}
	}
	return false
}
