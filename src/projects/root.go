package projects

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// rootFile holds the projects folder. It sits beside the motion file.
const rootFile = "root"

// defaultRoot is the projects folder under the home folder when no root file exists.
const defaultRoot = "d"

func (s *Store) rootPath() string {
	return filepath.Join(filepath.Dir(s.Dir), rootFile)
}

// Root returns the projects folder. A missing root file means the folder d
// under home. A file that cannot be read, or that holds no absolute path, is
// an error, so a fault never changes a default name without a word.
func (s *Store) Root(home string) (string, error) {
	data, err := os.ReadFile(s.rootPath())
	if errors.Is(err, fs.ErrNotExist) {
		return filepath.Join(home, defaultRoot), nil
	}
	if err != nil {
		return "", err
	}
	p := strings.TrimSuffix(string(data), "\n")
	if !validRoot(p) {
		return "", fmt.Errorf("the file %s must hold one absolute path. Run ccl project root {path} to set it", s.rootPath())
	}
	return p, nil
}

// SetRoot saves path, an absolute folder path, as the projects folder.
func (s *Store) SetRoot(path string) error {
	if !validRoot(path) {
		return fmt.Errorf("the projects folder must be one absolute path, not %q", path)
	}
	dir := filepath.Dir(s.rootPath())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return writeAtomic(dir, rootFile, path+"\n")
}

func validRoot(p string) bool {
	return filepath.IsAbs(p) && !strings.ContainsAny(p, "\r\n")
}

// DefaultName is the name of a new project at folder. A folder below root takes
// each part of its relative path, joined with hyphens. Any other folder, and
// root itself, takes its own name. It compares the given paths first, then
// their symlink-resolved forms. The result may fail ValidName.
func DefaultName(root, folder string) string {
	folder = filepath.Clean(folder)
	pairs := [][2]string{{filepath.Clean(root), folder}, {resolved(root), resolved(folder)}}
	for _, p := range pairs {
		rel, err := filepath.Rel(p[0], p[1])
		if err == nil && rel != "." && filepath.IsLocal(rel) {
			return strings.ReplaceAll(rel, string(filepath.Separator), "-")
		}
	}
	return filepath.Base(folder)
}

// resolved returns the real path of p, or the cleaned p when it does not resolve.
func resolved(p string) string {
	if target, err := filepath.EvalSymlinks(p); err == nil {
		return target
	}
	return filepath.Clean(p)
}
