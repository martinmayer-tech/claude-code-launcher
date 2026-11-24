package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// UninstallResult lists what Uninstall removed.
type UninstallResult struct {
	Removed []string `json:"removed"`
}

// Uninstall unloads the agent, removes the binary and, unless keepData is set,
// the data folder. It then removes each empty folder that install may have made.
// It refuses while a job is open.
func (i *Installer) Uninstall(ctx context.Context, keepData bool) (UninstallResult, error) {
	if err := i.refuseOpenJob(); err != nil {
		return UninstallResult{}, err
	}
	if !keepData {
		if err := i.checkDataDir(); err != nil {
			return UninstallResult{}, err
		}
	}
	var res UninstallResult
	remove := func(path string) error {
		err := os.RemoveAll(path)
		if err == nil && path != "" {
			res.Removed = append(res.Removed, path)
		}
		return err
	}
	plist := i.Agent.PlistPath()
	_, plistErr := os.Stat(plist)
	if err := i.Agent.Remove(ctx); err != nil {
		return res, err
	}
	if plistErr == nil {
		res.Removed = append(res.Removed, plist)
	}
	bin := BinaryPath(i.Home)
	if _, err := os.Lstat(bin); err == nil {
		if err := remove(bin); err != nil {
			return res, err
		}
	}
	if !keepData {
		if _, err := os.Lstat(i.DataDir); err == nil {
			if err := remove(i.DataDir); err != nil {
				return res, err
			}
		}
	}
	for _, dir := range []string{filepath.Dir(bin), filepath.Dir(plist), filepath.Dir(i.DataDir)} {
		i.pruneEmpty(dir)
	}
	return res, nil
}

// checkDataDir refuses to delete a folder that is not the ccl folder in the home.
func (i *Installer) checkDataDir() error {
	if !within(i.Home, i.DataDir) || filepath.Base(i.DataDir) != "ccl" {
		return fmt.Errorf("install: refusing to remove %q, which is not a folder named ccl inside %q", i.DataDir, i.Home)
	}
	return nil
}

// within reports whether path lies strictly inside root.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// pruneEmpty removes dir and each parent below home while the folder is empty.
func (i *Installer) pruneEmpty(dir string) {
	for within(i.Home, dir) {
		if err := os.Remove(dir); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				dir = filepath.Dir(dir)
				continue
			}
			return
		}
		dir = filepath.Dir(dir)
	}
}
