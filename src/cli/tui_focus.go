package cli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// newFocuser is a variable so tests can swap it.
var newFocuser = defaultFocuser

// sessionFocuser raises the window that a registry entry names.
type sessionFocuser struct {
	Terminal terminal.Focuser
	Registry *registry.Registry
}

// defaultFocuser wires the real terminal and registry.
func defaultFocuser() (*sessionFocuser, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &sessionFocuser{
		Terminal: &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")},
		Registry: registry.Open(dir),
	}, nil
}

// Focus finds the entry by name and raises its window.
func (f *sessionFocuser) Focus(ctx context.Context, name string) (string, error) {
	list, err := f.Registry.List()
	if err != nil {
		return "", err
	}
	for _, e := range list {
		if e.Name != name {
			continue
		}
		if e.WindowID == "" {
			return "", fmt.Errorf("session %s has no window to bring forward", name)
		}
		if err := f.Terminal.Focus(ctx, terminal.Window{ID: e.WindowID, TTY: e.TTY}); err != nil {
			return "", err
		}
		return fmt.Sprintf("Brought session %s to the front.", name), nil
	}
	return "", fmt.Errorf("%w: %q", registry.ErrNotFound, name)
}
