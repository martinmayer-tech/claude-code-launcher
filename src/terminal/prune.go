package terminal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LauncherUUID returns the uuid at the end of a ccl:{name}:{uuid} window title.
func LauncherUUID(title string) (string, bool) { return titleUUID(title) }

// launcherUUIDFromFile returns the uuid of a launcher-{uuid}.sh file name.
func launcherUUIDFromFile(name string) (string, bool) {
	id, ok := strings.CutPrefix(name, "launcher-")
	if !ok {
		return "", false
	}
	id, ok = strings.CutSuffix(id, ".sh")
	if !ok || !uuidRule.MatchString(id) {
		return "", false
	}
	return id, true
}

// PruneLaunchers removes each launcher-{uuid}.sh file in dir whose uuid is
// outside keep and whose modification time is before olderThan. It touches no
// other file and skips anything that is not a regular file. A missing folder
// is not an error. It returns the paths it removed and the first removal error.
func PruneLaunchers(dir string, keep map[string]bool, olderThan time.Time) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read launcher folder: %w", err)
	}
	var removed []string
	var first error
	for _, e := range entries {
		id, ok := launcherUUIDFromFile(e.Name())
		if !ok || keep[id] {
			continue
		}
		path := filepath.Join(dir, e.Name())
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || !info.ModTime().Before(olderThan) {
			continue
		}
		if err := os.Remove(path); err != nil {
			if first == nil {
				first = fmt.Errorf("remove launcher: %w", err)
			}
			continue
		}
		removed = append(removed, path)
	}
	return removed, first
}
