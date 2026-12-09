package cli

import (
	"fmt"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/sessions"
)

// DropOld removes each exited entry that is more than 7 days old. The TUI calls
// it once, before its first load.
func (tuiBackend) DropOld() error {
	reg, err := newLister()
	if err != nil {
		return err
	}
	entries, err := reg.Reconcile()
	if err != nil {
		return err
	}
	_, err = sessions.PruneExited(reg, entries, sessions.DropAge, time.Now())
	return err
}

// Forget removes the entry of one exited session. It refuses any other status.
func (tuiBackend) Forget(name string) (string, error) {
	reg, err := newLister()
	if err != nil {
		return "", err
	}
	entries, err := reg.Reconcile()
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.Name != name {
			continue
		}
		if e.Status != registry.StatusExited {
			return "", fmt.Errorf("%s is %s. Only an exited session can be removed", name, e.Status)
		}
		if err := reg.Remove(name); err != nil {
			return "", err
		}
		return "removed " + name, nil
	}
	return "", fmt.Errorf("%w: %s", registry.ErrNotFound, name)
}
