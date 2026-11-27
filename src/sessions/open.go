// Package sessions opens a Claude Code session in a Terminal window, with
// Remote Control when the request asks for it, and records it in the registry.
package sessions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// Errors that callers test with errors.Is.
var (
	// ErrNotGitRepo marks a folder that is missing or holds no .git.
	ErrNotGitRepo = errors.New("not a git repo")
	// ErrInvalidName marks a name that breaks the name rule.
	ErrInvalidName = errors.New("invalid session name")
	// ErrNameInUse marks an explicit name that a registry entry holds.
	ErrNameInUse = errors.New("session name is in use")
)

const (
	maxNameLen = 64
	// maxAttempts bounds the retries when another open takes a default name first.
	maxAttempts = 5
)

var nameRule = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Request asks for one new session.
type Request struct {
	// Repo is the repo folder.
	Repo string
	// Name is an explicit session name. It defaults to the base name of Repo.
	Name string
	// RemoteControl turns Remote Control on for the session. It defaults to off.
	RemoteControl bool
}

// Result describes an opened session.
type Result struct {
	Name      string
	SessionID string
	Window    terminal.Window
	// AwaitsTrust is true because the folder-trust state cannot be read.
	AwaitsTrust bool
}

// Opener opens sessions. Terminal and Registry are required.
type Opener struct {
	Terminal terminal.Terminal
	Registry *registry.Registry
	// NewID makes the session id. It defaults to terminal.NewUUID.
	NewID func() string

	// beforeAdd runs before each registry write. Tests use it to model a race.
	beforeAdd func()
}

// Open checks the folder, picks a name, opens a window that runs claude, and
// records a running entry. It passes --remote-control only when the request
// asks for it. If the registry write fails, it
// closes the window.
func (o *Opener) Open(ctx context.Context, req Request) (Result, error) {
	if err := checkRepo(req.Repo); err != nil {
		return Result{}, err
	}
	base := req.Name
	if base == "" {
		base = filepath.Base(req.Repo)
	}
	if !validName(base) {
		hint := ""
		if req.Name == "" {
			hint = ". Pass --name"
		}
		return Result{}, fmt.Errorf("%w: %q%s", ErrInvalidName, base, hint)
	}
	newID := o.NewID
	if newID == nil {
		newID = terminal.NewUUID
	}
	for range maxAttempts {
		entries, err := o.Registry.List()
		if err != nil {
			return Result{}, err
		}
		name, err := pickName(base, req.Name != "", entries)
		if err != nil {
			return Result{}, err
		}
		id := newID()
		args := []string{"--session-id", id, "--name", name}
		if req.RemoteControl {
			args = append(args, "--remote-control", name)
		}
		win, err := o.Terminal.Open(ctx, terminal.OpenRequest{
			Name:    name,
			Dir:     req.Repo,
			Command: "claude",
			Args:    args,
		})
		if err != nil {
			return Result{}, err
		}
		if o.beforeAdd != nil {
			o.beforeAdd()
		}
		err = o.Registry.Add(registry.Entry{
			Name: name, RepoPath: req.Repo, SessionID: id,
			WindowID: win.ID, TTY: win.TTY, Status: registry.StatusRunning,
			RemoteControl: req.RemoteControl,
		})
		if err == nil {
			return Result{Name: name, SessionID: id, Window: win, AwaitsTrust: true}, nil
		}
		_ = o.Terminal.Close(context.WithoutCancel(ctx), win)
		if !errors.Is(err, registry.ErrExists) {
			return Result{}, err
		}
		if req.Name != "" {
			return Result{}, fmt.Errorf("%w: %s", ErrNameInUse, name)
		}
	}
	return Result{}, fmt.Errorf("%w: no free name after %d tries", ErrNameInUse, maxAttempts)
}

// checkRepo requires an existing folder that holds .git as a folder or a file.
func checkRepo(dir string) error {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("%w: %q is not a folder", ErrNotGitRepo, dir)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return fmt.Errorf("%w: %q holds no .git", ErrNotGitRepo, dir)
	}
	return nil
}

func validName(s string) bool {
	return len(s) <= maxNameLen && s != "." && s != ".." && nameRule.MatchString(s)
}

// pickName returns base when no entry holds it. An explicit name that an
// entry holds fails. A default name takes the first free suffix -2, -3, and so on.
func pickName(base string, explicit bool, entries []registry.Entry) (string, error) {
	taken := make(map[string]bool, len(entries))
	for _, e := range entries {
		taken[e.Name] = true
	}
	if !taken[base] {
		return base, nil
	}
	if explicit {
		return "", fmt.Errorf("%w: %s", ErrNameInUse, base)
	}
	for n := 2; ; n++ {
		if name := fmt.Sprintf("%s-%d", base, n); !taken[name] {
			return name, nil
		}
	}
}
