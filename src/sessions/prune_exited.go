package sessions

import (
	"errors"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
)

// DropAge is how old an exited entry must be before ccl list and the first load
// of the TUI drop it.
const DropAge = 7 * 24 * time.Hour

// PruneExited removes each entry whose status is exited from the registry. With
// olderThan above 0, it removes only an entry whose updatedAt is more than
// olderThan before now. It removes no entry of another status. It returns the
// removed names in the order of entries. An entry that another process already
// removed counts as removed by nobody, and gives no error.
func PruneExited(reg *registry.Registry, entries []registry.Entry, olderThan time.Duration, now time.Time) ([]string, error) {
	var removed []string
	for _, e := range entries {
		if e.Status != registry.StatusExited {
			continue
		}
		if olderThan > 0 && now.Sub(e.UpdatedAt) <= olderThan {
			continue
		}
		err := reg.Remove(e.Name)
		if errors.Is(err, registry.ErrNotFound) {
			continue
		}
		if err != nil {
			return removed, err
		}
		removed = append(removed, e.Name)
	}
	return removed, nil
}
