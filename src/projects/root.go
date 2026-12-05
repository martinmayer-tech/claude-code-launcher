package projects

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	rootFile = "root"
	// defaultRootDir is the projects folder under the home folder.
	defaultRootDir = "d"
)

// rootPath is the root file. It sits beside the projects folder, as the motion
// file does.
func (s *Store) rootPath() string {
	return filepath.Join(filepath.Dir(s.Dir), rootFile)
}

// Root returns the projects folder, which default project names start from. A
// missing or unreadable file, or any text but an absolute path, means {home}/d.
func (s *Store) Root(home string) string {
	data, err := os.ReadFile(s.rootPath())
	if p := strings.TrimSpace(string(data)); err == nil && filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(home, defaultRootDir)
}

// SetRoot writes the projects folder. The path must be absolute.
func (s *Store) SetRoot(path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("the projects folder %q must be an absolute path", path)
	}
	dir := filepath.Dir(s.rootPath())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return writeAtomic(dir, rootFile, path+"\n")
}

// DefaultName is the project name for folder when the user gives none. A folder
// under root takes the parts of its relative path, joined with hyphens. Any
// other folder, root included, takes its own name. It compares the given forms
// of both paths first, and then their resolved forms.
func DefaultName(root, folder string) string {
	for _, r := range pathForms(root) {
		for _, f := range pathForms(folder) {
			rel, err := filepath.Rel(r, f)
			if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			return strings.ReplaceAll(rel, string(filepath.Separator), "-")
		}
	}
	return filepath.Base(folder)
}
