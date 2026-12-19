package registry

import (
	"fmt"
	"os/exec"
	"strings"
)

// PIDProber reports the tty and command line of one process. The registry
// uses it to match a Claude Code session file to a ccl entry by process.
type PIDProber interface {
	Probe(pid int) (tty, command string, err error)
}

// psProber runs `ps -o tty=,command= -p {pid}`.
type psProber struct {
	run func(name string, args ...string) ([]byte, error)
}

func defaultPIDProber() PIDProber {
	return psProber{run: func(name string, args ...string) ([]byte, error) {
		return exec.Command(name, args...).Output()
	}}
}

// Probe returns the tty name, such as ttys003, and the command line. A process
// with no tty gives the name `??`.
func (p psProber) Probe(pid int) (string, string, error) {
	if pid <= 0 {
		return "", "", fmt.Errorf("registry: invalid pid %d", pid)
	}
	out, err := p.run("ps", "-o", "tty=,command=", "-p", fmt.Sprint(pid))
	if err != nil {
		return "", "", err
	}
	line := strings.TrimSpace(string(out))
	tty, command, _ := strings.Cut(line, " ")
	if tty == "" {
		return "", "", fmt.Errorf("registry: no process %d", pid)
	}
	return tty, strings.TrimSpace(command), nil
}

// onTTY returns the live session files whose process runs claude, by tty
// name without the /dev/ prefix. A failed probe leaves its file out. When two
// files share a tty, the lower pid wins, because found is in pid order.
func (r *Registry) onTTY(found []External) map[string]External {
	out := map[string]External{}
	if r.pids == nil {
		return out
	}
	for _, e := range found {
		tty, cmd, err := r.pids.Probe(e.PID)
		if err != nil || !runsClaude(strings.Fields(cmd)) {
			continue
		}
		name := strings.TrimPrefix(tty, "/dev/")
		if name == "" || name == "??" {
			continue
		}
		if _, dup := out[name]; !dup {
			out[name] = e
		}
	}
	return out
}
