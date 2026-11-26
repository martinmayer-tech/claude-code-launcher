package hub

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// ErrNameInUse marks a registry entry named hub that does not carry the hub flag.
var ErrNameInUse = errors.New("a session named hub exists and is not the hub")

const (
	// Name is the window name and the registry name of the hub.
	Name = "hub"
	// RemoteName is the Remote Control name that the phone app lists.
	RemoteName = "Launcher"
	// maxStatus caps the update status text in bytes.
	maxStatus = 4096
)

// Processes reports the command lines of the processes on one tty.
type Processes interface {
	OnTTY(tty string) ([]string, error)
}

// Starter opens the hub. Every field except NewID is required.
type Starter struct {
	Terminal terminal.Terminal
	Registry *registry.Registry
	Procs    Processes
	// Dir is the hub folder.
	Dir string
	// StatusFile is the update status file. A missing file means no status.
	StatusFile string
	// HealthDir is the folder that holds hub-health.json. ClearStopped needs it.
	HealthDir string
	// NewID makes the session id of a new hub. It defaults to terminal.NewUUID.
	NewID func() string

	// beforeAdd runs before the registry write. Tests use it to model a race.
	beforeAdd func()
}

// Result describes the hub after Start.
type Result struct {
	Name      string
	SessionID string
	Window    terminal.Window
	// Resumed is true when Start reopened the hub's own session.
	Resumed bool
	// AlreadyRunning is true when a hub already ran and Start opened no window.
	AlreadyRunning bool
	// UpdateStatus is the cleaned text of the update status file.
	UpdateStatus string
}

// Start opens the hub, or reports the running one. It writes the hub folder,
// resumes the hub session id when an entry holds one, and records the entry
// with the hub flag. If the registry write fails, it closes the window.
func (s *Starter) Start(ctx context.Context) (Result, error) {
	status, err := readStatus(s.StatusFile)
	if err != nil {
		return Result{}, err
	}
	entries, err := s.Registry.List()
	if err != nil {
		return Result{}, err
	}
	hub, found, err := findHub(entries)
	if err != nil {
		return Result{}, err
	}
	alive, err := s.alive(hub, found)
	if err != nil {
		return Result{}, err
	}
	if alive {
		return running(hub, status), nil
	}
	if err := Install(s.Dir); err != nil {
		return Result{}, err
	}
	id, args := s.launchArgs(hub, found)
	before := s.hubWindows(ctx)
	win, err := s.Terminal.Open(ctx, terminal.OpenRequest{Name: Name, Dir: s.Dir, Command: "claude", Args: args})
	if err != nil {
		s.closeStrays(ctx, before)
		return Result{}, err
	}
	if s.beforeAdd != nil {
		s.beforeAdd()
	}
	if err := s.record(hub, found, id, win); err != nil {
		_ = s.Terminal.Close(context.WithoutCancel(ctx), win)
		if errors.Is(err, registry.ErrExists) {
			return Result{Name: Name, AlreadyRunning: true, UpdateStatus: status}, nil
		}
		return Result{}, err
	}
	return Result{Name: Name, SessionID: id, Window: win, Resumed: found, UpdateStatus: status}, nil
}

// ClearStopped ends the supervisor's stopped state. It does nothing without a
// HealthDir.
func (s *Starter) ClearStopped() error {
	if s.HealthDir == "" {
		return nil
	}
	return ClearStopped(s.HealthDir)
}

// hubWindows returns the ids of the open hub windows, or nil when the
// terminal cannot list them.
func (s *Starter) hubWindows(ctx context.Context) map[string]bool {
	l, ok := s.Terminal.(terminal.Lister)
	if !ok {
		return nil
	}
	ws, err := l.List(ctx)
	if err != nil {
		return nil
	}
	ids := map[string]bool{}
	for _, w := range ws {
		ids[w.ID] = true
	}
	return ids
}

// closeStrays closes each hub window that opened after the snapshot. A failed
// Open can leave one, and the failed start returns no handle for it. With no
// snapshot it closes nothing.
func (s *Starter) closeStrays(ctx context.Context, before map[string]bool) {
	l, ok := s.Terminal.(terminal.Lister)
	if !ok || before == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	ws, err := l.List(ctx)
	if err != nil {
		return
	}
	for _, w := range ws {
		if !before[w.ID] && strings.HasPrefix(w.Title, "ccl:"+Name+":") {
			_ = s.Terminal.Close(ctx, w)
		}
	}
}

// Running reports whether the hub runs. It holds true only when an entry
// carries the hub flag, has a tty, and the tty runs a claude process.
func (s *Starter) Running() (bool, error) {
	entries, err := s.Registry.List()
	if err != nil {
		return false, err
	}
	hub, found, err := findHub(entries)
	if err != nil {
		return false, err
	}
	return s.alive(hub, found)
}

// alive tests the tty of the hub entry for a claude process.
func (s *Starter) alive(hub registry.Entry, found bool) (bool, error) {
	if !found || hub.TTY == "" {
		return false, nil
	}
	cmds, err := s.Procs.OnTTY(hub.TTY)
	if err != nil {
		return false, err
	}
	return runsClaude(cmds), nil
}

func running(e registry.Entry, status string) Result {
	return Result{
		Name: e.Name, SessionID: e.SessionID, Window: terminal.Window{ID: e.WindowID, TTY: e.TTY},
		AlreadyRunning: true, UpdateStatus: status,
	}
}

// findHub returns the entry that carries the hub flag. An entry named hub
// without the flag fails, because Add would clash with it.
func findHub(entries []registry.Entry) (registry.Entry, bool, error) {
	for _, e := range entries {
		if e.Hub {
			return e, true, nil
		}
	}
	for _, e := range entries {
		if e.Name == Name {
			return registry.Entry{}, false, fmt.Errorf("%w: rename or close it first", ErrNameInUse)
		}
	}
	return registry.Entry{}, false, nil
}

// launchArgs returns the session id and the claude arguments. A hub with an
// entry resumes its own session. A new hub gets a new id.
func (s *Starter) launchArgs(hub registry.Entry, found bool) (string, []string) {
	tail := []string{"--name", Name, "--remote-control", RemoteName}
	if found {
		return hub.SessionID, append([]string{"--resume", hub.SessionID}, tail...)
	}
	newID := s.NewID
	if newID == nil {
		newID = terminal.NewUUID
	}
	id := newID()
	return id, append([]string{"--session-id", id}, tail...)
}

// record writes the entry for the window. An existing hub entry keeps its
// session id and its hub flag.
func (s *Starter) record(hub registry.Entry, found bool, id string, win terminal.Window) error {
	if found {
		return s.Registry.Update(hub.Name, func(e *registry.Entry) {
			e.WindowID, e.TTY, e.Status = win.ID, win.TTY, registry.StatusRunning
		})
	}
	return s.Registry.Add(registry.Entry{
		Name: Name, RepoPath: s.Dir, SessionID: id, WindowID: win.ID, TTY: win.TTY,
		Status: registry.StatusRunning, Hub: true,
	})
}

// runsClaude reports whether any command line runs the claude program. The
// first word must name claude, or node must run a claude-code script.
func runsClaude(cmds []string) bool {
	for _, c := range cmds {
		tokens := strings.Fields(c)
		if len(tokens) == 0 {
			continue
		}
		switch filepath.Base(tokens[0]) {
		case "claude":
			return true
		case "node":
			if len(tokens) > 1 && strings.Contains(tokens[1], "claude-code") {
				return true
			}
		}
	}
	return false
}

// readStatus returns the status file text with control characters removed,
// except newline, and cut at maxStatus bytes. A missing file gives "".
func readStatus(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("update status: %w", err)
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, 4*maxStatus)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", fmt.Errorf("update status: %w", err)
	}
	clean := strings.Map(func(r rune) rune {
		if r == '\n' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, strings.ToValidUTF8(string(buf[:n]), ""))
	if len(clean) > maxStatus {
		clean = strings.ToValidUTF8(clean[:maxStatus], "")
	}
	return clean, nil
}
