package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

const (
	// legacyLabel is the launchd label of the removed hub supervisor job.
	legacyLabel = "com.ccl.hub-supervisor"
)

// LegacyPlist returns the path of the old supervisor plist under home.
func LegacyPlist(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", legacyLabel+".plist")
}

// legacyPaths lists the data paths that an old hub install left behind.
func legacyPaths(dataDir string) []string {
	return []string{
		filepath.Join(dataDir, "hub"),
		filepath.Join(dataDir, "hub-health.json"),
		filepath.Join(dataDir, "logs", "hub-supervisor.log"),
	}
}

// removeLegacy boots out the old supervisor job and deletes its plist and
// hub files. It ignores a bootout failure and a missing path. It returns
// the paths it deleted and the first other error.
func (i *Installer) removeLegacy(ctx context.Context) ([]string, error) {
	_, _ = i.Runner.Run(ctx, lifecycle.Cmd{Path: launchctl, Args: []string{"bootout", fmt.Sprintf("gui/%d/%s", i.UID, legacyLabel)}})
	var removed []string
	for _, p := range append([]string{LegacyPlist(i.Home)}, legacyPaths(i.DataDir)...) {
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err := os.RemoveAll(p); err != nil {
			return removed, fmt.Errorf("install: remove %s: %w", p, err)
		}
		removed = append(removed, p)
	}
	return removed, nil
}

// removeHubEntry drops the registry entry of the old hub folder through the
// registry API. It does nothing when the installer has no registry.
func (i *Installer) removeHubEntry() error {
	if i.Registry == nil {
		return nil
	}
	if _, err := i.Registry.RemoveByRepoPath(filepath.Join(i.DataDir, "hub")); err != nil {
		return fmt.Errorf("install: remove the hub entry: %w", err)
	}
	return nil
}
