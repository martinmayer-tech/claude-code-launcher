package sessions

import (
	"context"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// LauncherGrace is how long a launcher stays before the prune may remove it.
// A launcher that a concurrent open just wrote has no registered window yet.
const LauncherGrace = time.Minute

// PruneLaunchers removes the launchers of ended sessions from dir. It keeps the
// launcher of every live window except a window that belongs to an exited
// entry, and it keeps any launcher younger than LauncherGrace. If the window
// list fails, it removes nothing and returns the error.
func PruneLaunchers(ctx context.Context, dir string, l terminal.Lister, entries []registry.Entry, now time.Time) error {
	windows, err := l.List(ctx)
	if err != nil {
		return err
	}
	ended := map[string]bool{}
	for _, e := range entries {
		if e.Status != registry.StatusExited {
			continue
		}
		if w, ok := findWindow(e, windows); ok {
			ended[w.ID] = true
		}
	}
	keep := map[string]bool{}
	for _, w := range windows {
		if ended[w.ID] {
			continue
		}
		if id, ok := terminal.LauncherUUID(w.Title); ok {
			keep[id] = true
		}
	}
	_, err = terminal.PruneLaunchers(dir, keep, now.Add(-LauncherGrace))
	return err
}
