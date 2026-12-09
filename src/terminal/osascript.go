package terminal

import (
	"bytes"
	"context"
	_ "embed" // embeds the fixed AppleScript files
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// osascriptPath is the only program the adapter runs.
const osascriptPath = "/usr/bin/osascript"

// defaultTimeout bounds each call when AppleScript.Timeout is zero.
const defaultTimeout = 15 * time.Second

// The scripts are fixed files. No caller value enters their source.
var (
	//go:embed scripts/open.applescript
	openScript string
	//go:embed scripts/close.applescript
	closeScript string
	//go:embed scripts/list.applescript
	listScript string
	//go:embed scripts/send.applescript
	sendScript string
	//go:embed scripts/focus.applescript
	focusScript string
)

// Runner runs a program and returns its output. ExecRunner is the real one.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error)
}

// ExecRunner runs programs with exec.Command and no shell.
type ExecRunner struct{}

// Run starts name with args and waits for it or for ctx.
func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// AppleScript drives real Terminal through /usr/bin/osascript.
type AppleScript struct {
	// Dir is the private folder for launcher scripts and the AppleScript files.
	Dir string
	// Runner runs osascript. It defaults to ExecRunner.
	Runner Runner
	// Timeout bounds each call. It defaults to 15 seconds.
	Timeout time.Duration
	// NewID returns the uuid of a window. It defaults to NewUUID.
	NewID func() string
}

func (a *AppleScript) runner() Runner {
	if a.Runner == nil {
		return ExecRunner{}
	}
	return a.Runner
}

func (a *AppleScript) timeout() time.Duration {
	if a.Timeout <= 0 {
		return defaultTimeout
	}
	return a.Timeout
}

// Open writes the launcher, runs open.applescript, and returns the window.
func (a *AppleScript) Open(ctx context.Context, req OpenRequest) (Window, error) {
	if err := validate(req); err != nil {
		return Window{}, err
	}
	newID := a.NewID
	if newID == nil {
		newID = NewUUID
	}
	uuid := newID()
	launcher, err := writeLauncher(a.Dir, uuid, req)
	if err != nil {
		return Window{}, err
	}
	title := Title(req.Name, uuid)
	out, err := a.run(ctx, "open.applescript", openScript, launcher, title)
	if err != nil {
		// A timeout or a cancel may follow a window that already exists, and
		// Terminal may not have started the launcher. Only a plain osascript
		// failure proves that no window opened (ADR 0000019).
		if !errors.Is(err, ErrTimeout) && ctx.Err() == nil {
			_ = removeLauncher(launcher)
		}
		return Window{}, err
	}
	id, tty, ok := strings.Cut(strings.TrimSpace(string(out)), "\t")
	if _, numErr := strconv.Atoi(id); !ok || numErr != nil || tty == "" {
		// The window exists and Terminal may not have started the launcher yet.
		// Close removes the launcher by the title uuid (ADR 0000019).
		return Window{}, fmt.Errorf("open: unexpected osascript output %q", out)
	}
	return Window{ID: id, TTY: tty, Title: title, Launcher: launcher}, nil
}

// Close runs close.applescript for the window and removes its launcher. If the
// window holds no launcher path, Close finds the launcher from the title.
func (a *AppleScript) Close(ctx context.Context, w Window) error {
	if err := checkWindowID(w.ID); err != nil {
		return err
	}
	if _, err := a.run(ctx, "close.applescript", closeScript, w.ID); err != nil {
		return err
	}
	launcher := w.Launcher
	if launcher == "" {
		if uuid, ok := titleUUID(w.Title); ok {
			launcher = launcherPath(a.Dir, uuid)
		}
	}
	return removeLauncher(launcher)
}

// List runs list.applescript and returns each window with its id, tty, and title.
// A line that does not hold three tab-separated fields is skipped.
func (a *AppleScript) List(ctx context.Context) ([]Window, error) {
	out, err := a.run(ctx, "list.applescript", listScript)
	if err != nil {
		return nil, err
	}
	var windows []Window
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.SplitN(strings.TrimRight(line, "\r"), "\t", 3)
		if len(f) != 3 || checkWindowID(f[0]) != nil || f[1] == "" {
			continue
		}
		windows = append(windows, Window{ID: f[0], TTY: f[1], Title: f[2]})
	}
	return windows, nil
}

// Send types one line into the window's tab with send.applescript. The text
// reaches the script through argv only.
func (a *AppleScript) Send(ctx context.Context, w Window, text string) error {
	if err := checkWindowID(w.ID); err != nil {
		return err
	}
	if err := validateLine(text); err != nil {
		return err
	}
	_, err := a.run(ctx, "send.applescript", sendScript, w.ID, text)
	return err
}

// Focus runs focus.applescript to bring the window to the front. The window id
// reaches the script through argv only.
func (a *AppleScript) Focus(ctx context.Context, w Window) error {
	if err := checkWindowID(w.ID); err != nil {
		return err
	}
	_, err := a.run(ctx, "focus.applescript", focusScript, w.ID)
	return err
}

// run writes the fixed script file, runs it under the timeout, and maps errors.
func (a *AppleScript) run(ctx context.Context, file, source string, args ...string) ([]byte, error) {
	script, err := a.ensureScript(file, source)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, a.timeout())
	defer cancel()
	argv := append([]string{script}, args...)
	stdout, stderr, err := a.runner().Run(callCtx, osascriptPath, argv...)
	if err == nil {
		return stdout, nil
	}
	return nil, mapError(ctx, callCtx, file, err, stderr)
}

// ensureScript writes the embedded source into Dir unless the file already holds it.
func (a *AppleScript) ensureScript(file, source string) (string, error) {
	if err := ensurePrivateDir(a.Dir); err != nil {
		return "", err
	}
	path := filepath.Join(a.Dir, file)
	if have, err := os.ReadFile(path); err == nil && string(have) == source {
		return path, nil
	}
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		return "", fmt.Errorf("write %s: %w", file, err)
	}
	return path, nil
}

// mapError turns a failed call into one of the package errors.
func mapError(ctx, callCtx context.Context, file string, err error, stderr []byte) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s: %w", file, ctx.Err())
	}
	if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", file, ErrTimeout)
	}
	msg := strings.TrimSpace(string(stderr))
	switch {
	case strings.Contains(msg, "(-1743)"):
		return fmt.Errorf("%w: allow ccl to control Terminal in System Settings > Privacy & Security > Automation", ErrPermission)
	case (strings.Contains(msg, "(-1728)") || strings.Contains(msg, "(-1719)")) && (file == "close.applescript" || file == "send.applescript" || file == "focus.applescript"):
		return fmt.Errorf("%w: %s", ErrWindowNotFound, msg)
	}
	return fmt.Errorf("%s: %w: %s", file, err, msg)
}
