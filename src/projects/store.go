package projects

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	// ErrInvalidName means the name fails the name rule.
	ErrInvalidName = errors.New("invalid project name")
	// ErrExists means a project of that name exists.
	ErrExists = errors.New("project exists")
	// ErrNotFound means no project has that name.
	ErrNotFound = errors.New("no such project")
)

const pathFile = "path"

// Project is one project: its name and its folder.
type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Store reads and writes the project folders under Dir.
type Store struct {
	// Dir is the projects folder, for example ~/Library/Application Support/ccl/projects.
	Dir string
}

func (s *Store) folder(name string) (string, error) {
	if !ValidName(name) {
		return "", fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	return filepath.Join(s.Dir, name), nil
}

// Add creates the project folder and writes its path file. It fails with
// ErrExists when the name is taken, and leaves no half-written folder.
func (s *Store) Add(name, path string) error {
	dir, err := s.folder(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%w: %q", ErrExists, name)
		}
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, pathFile), []byte(path+"\n"), 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return err
	}
	return nil
}

// Get returns the project of that name.
func (s *Store) Get(name string) (Project, error) {
	dir, err := s.folder(name)
	if err != nil {
		return Project{}, err
	}
	data, err := os.ReadFile(filepath.Join(dir, pathFile))
	if errors.Is(err, fs.ErrNotExist) {
		if _, serr := os.Stat(dir); errors.Is(serr, fs.ErrNotExist) {
			return Project{}, fmt.Errorf("%w: %q", ErrNotFound, name)
		}
		return Project{}, fmt.Errorf("project folder %s has no %s file", dir, pathFile)
	}
	if err != nil {
		return Project{}, err
	}
	p := strings.TrimSpace(string(data))
	if !filepath.IsAbs(p) {
		return Project{}, fmt.Errorf("project folder %s: the %s file must hold an absolute path", dir, pathFile)
	}
	return Project{Name: name, Path: p}, nil
}

// List returns every project, sorted by name. A missing folder gives an empty list.
func (s *Store) List() ([]Project, error) {
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []Project{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []Project{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		p, err := s.Get(e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Remove deletes the project folder. It never touches the project's own folder.
func (s *Store) Remove(name string) error {
	dir, err := s.folder(name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %q", ErrNotFound, name)
	}
	return os.RemoveAll(dir)
}
