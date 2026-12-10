package projects

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var (
	// ErrGroupExists means a group of that name exists.
	ErrGroupExists = errors.New("group exists")
	// ErrGroupNotFound means no group has that name.
	ErrGroupNotFound = errors.New("no such group")
)

// groupsDir holds one file for each group. It sits beside the projects folder.
const groupsDir = "groups"

// Group is one named list of projects, in the order the human saved.
type Group struct {
	Name     string   `json:"name"`
	Projects []string `json:"projects"`
}

func (s *Store) groupsPath() string {
	return filepath.Join(filepath.Dir(s.Dir), groupsDir)
}

// finderFile is the file Finder writes into a folder. It is never a group.
const finderFile = ".DS_Store"

func validGroupName(name string) bool {
	return ValidName(name) && !strings.EqualFold(name, finderFile)
}

// groupNameError reports a group name that fails the name rule. It matches
// ErrInvalidName and names a group, not a project.
type groupNameError string

func (e groupNameError) Error() string { return fmt.Sprintf("invalid group name: %q", string(e)) }

// Unwrap returns ErrInvalidName.
func (e groupNameError) Unwrap() error { return ErrInvalidName }

func (s *Store) groupFile(name string) (string, error) {
	if !validGroupName(name) {
		return "", groupNameError(name)
	}
	return filepath.Join(s.groupsPath(), name), nil
}

// writeGroup replaces a group file. The temporary file sits outside the groups
// folder, so a write that stops halfway never reads as a group.
func (s *Store) writeGroup(name string, members []string) error {
	var text strings.Builder
	for _, m := range members {
		text.WriteString(m + "\n")
	}
	if err := os.MkdirAll(s.groupsPath(), 0o700); err != nil {
		return err
	}
	return writeAtomicFrom(filepath.Dir(s.Dir), ".group-*", filepath.Join(s.groupsPath(), name), text.String())
}

// AddGroup saves a new group. It fails with ErrGroupExists for a taken name and
// ErrNotFound for unknown projects, names each one, and then writes nothing. A
// project name must match a saved project exactly. A repeated name saves once.
func (s *Store) AddGroup(name string, members []string) error {
	file, err := s.groupFile(name)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	saved := map[string]bool{}
	for _, e := range entries {
		saved[e.Name()] = e.IsDir()
	}
	var list, unknown []string
	for _, m := range members {
		if !ValidName(m) {
			return fmt.Errorf("%w: %q", ErrInvalidName, m)
		}
		switch {
		case !saved[m]:
			unknown = append(unknown, fmt.Sprintf("%q", m))
		case !slices.Contains(list, m):
			list = append(list, m)
		}
	}
	var taken, missing error
	if _, err := os.Stat(file); err == nil {
		taken = fmt.Errorf("%w: %q", ErrGroupExists, name)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(unknown) > 0 {
		missing = fmt.Errorf("%w: %s", ErrNotFound, strings.Join(unknown, ", "))
	}
	switch {
	case taken != nil && missing != nil:
		return fmt.Errorf("%w. %w", taken, missing)
	case taken != nil:
		return taken
	case missing != nil:
		return missing
	}
	return s.writeGroup(name, list)
}

// Group returns the project names of a group, in the saved order.
func (s *Store) Group(name string) ([]string, error) {
	file, err := s.groupFile(name)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %q", ErrGroupNotFound, name)
	}
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(data)), nil
}

// Groups returns every group, sorted by name. A missing folder gives an empty list.
func (s *Store) Groups() ([]Group, error) {
	entries, err := os.ReadDir(s.groupsPath())
	if errors.Is(err, fs.ErrNotExist) {
		return []Group{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []Group{}
	for _, e := range entries {
		if e.IsDir() || !validGroupName(e.Name()) {
			continue
		}
		members, err := s.Group(e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, Group{Name: e.Name(), Projects: members})
	}
	return out, nil
}

// RemoveGroup deletes a group. It never touches the projects.
func (s *Store) RemoveGroup(name string) error {
	file, err := s.groupFile(name)
	if err != nil {
		return err
	}
	err = os.Remove(file)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %q", ErrGroupNotFound, name)
	}
	return err
}

// groupUpdate reads every group before the project folder dir changes, and
// returns the write that puts replacement in its place. An empty replacement
// drops the project. It matches by folder, so another spelling of a name on a
// file system that ignores case still matches.
func (s *Store) groupUpdate(dir, replacement string) (func() error, error) {
	target, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	groups, err := s.Groups()
	if err != nil {
		return nil, err
	}
	var changed []Group
	for _, g := range groups {
		list := []string{}
		hit := false
		for _, m := range g.Projects {
			if ValidName(m) {
				if info, err := os.Stat(filepath.Join(s.Dir, m)); err == nil && os.SameFile(info, target) {
					hit, m = true, replacement
				}
			}
			if m != "" && !slices.Contains(list, m) {
				list = append(list, m)
			}
		}
		if hit {
			changed = append(changed, Group{Name: g.Name, Projects: list})
		}
	}
	return func() error {
		for _, g := range changed {
			if err := s.writeGroup(g.Name, g.Projects); err != nil {
				return fmt.Errorf("the project changed, but group %q did not: %w", g.Name, err)
			}
		}
		return nil
	}, nil
}
