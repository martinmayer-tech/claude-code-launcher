package cli

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// externalPrefix starts the name of a session that ccl did not open. The rest
// of the name is the pid.
const externalPrefix = "external-"

var externalNamePattern = regexp.MustCompile(`^external-[0-9]+$`)

// ttyPattern is the form of the tty name that ps prints.
var ttyPattern = regexp.MustCompile(`^ttys[0-9]+$`)

// externalName is the row name of an external session.
func externalName(pid int) string { return externalPrefix + strconv.Itoa(pid) }

// isExternalName reports whether a name has the form of an external row.
func isExternalName(name string) bool { return externalNamePattern.MatchString(name) }

// externalSessions returns the live Claude Code sessions that ccl did not
// open and that run in a project folder. The folder must equal the project
// folder. A failure to read the session files or the projects gives none,
// because it must never fail a command.
func externalSessions(reg *registry.Registry) []registry.External {
	found, err := reg.External()
	if err != nil || len(found) == 0 {
		return nil
	}
	store, err := projectStore()
	if err != nil {
		return nil
	}
	list, err := store.List()
	if err != nil {
		return nil
	}
	folders := make(map[string]bool, len(list))
	for _, p := range list {
		folders[filepath.Clean(p.Path)] = true
	}
	var out []registry.External
	for _, e := range found {
		if folders[filepath.Clean(e.CWD)] {
			out = append(out, e)
		}
	}
	return out
}

// windowFocuser lists Terminal windows and brings one forward.
type windowFocuser interface {
	terminal.Lister
	terminal.Focuser
}

// newExternalFocuser is a variable so tests can swap it.
var newExternalFocuser = func() (windowFocuser, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")}, nil
}

// ttyOf is a variable so tests can swap the process run.
var ttyOf = defaultTTYOf

// defaultTTYOf asks ps for the tty of a pid. The pid is an integer that the
// session reader decoded, and it passes as one argument.
func defaultTTYOf(pid int) (string, error) {
	if pid <= 0 {
		return "", fmt.Errorf("invalid pid %d", pid)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ps", "-o", "tty=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return "", err
	}
	return parseTTY(string(out))
}

// parseTTY turns the ps output into a device path. A process with no tty
// prints ??, and any other form is refused.
func parseTTY(out string) (string, error) {
	name := strings.TrimSpace(out)
	if !ttyPattern.MatchString(name) {
		return "", fmt.Errorf("no tty in %q", name)
	}
	return "/dev/" + name, nil
}

// FocusExternal brings the window of an external session to the front. It
// finds the window by the tty of the pid.
func (tuiBackend) FocusExternal(pid int) (string, error) {
	name := externalName(pid)
	tty, err := ttyOf(pid)
	if err != nil {
		return "", fmt.Errorf("session %s has no window to bring forward: %w", name, err)
	}
	f, err := newExternalFocuser()
	if err != nil {
		return "", err
	}
	ctx := context.Background()
	windows, err := f.List(ctx)
	if err != nil {
		return "", err
	}
	for _, w := range windows {
		if w.TTY == tty {
			if err := f.Focus(ctx, w); err != nil {
				return "", err
			}
			return fmt.Sprintf("Brought session %s to the front.", name), nil
		}
	}
	return "", errors.New("session " + name + " has no Terminal window on " + tty)
}
