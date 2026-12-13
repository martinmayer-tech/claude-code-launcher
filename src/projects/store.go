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

const (
	pathFile          = "path"
	remoteControlFile = "remote-control"
	motionFile        = "motion"
	notifyFile        = "notify"
)

// Project is one project: its name and its folder.
type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// RemoteControl is true only when the remote-control file holds "on".
	RemoteControl bool `json:"remoteControl"`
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
	return Project{Name: name, Path: p, RemoteControl: readRemoteControl(dir)}, nil
}

// readRemoteControl reads the setting. A missing or unreadable file, or any
// text but "on", means off, so a fault never turns Remote Control on.
func readRemoteControl(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, remoteControlFile))
	return err == nil && strings.TrimSpace(string(data)) == "on"
}

// SetRemoteControl writes "on" or "off" to the project's remote-control file.
// It fails with ErrNotFound for a project that does not exist.
func (s *Store) SetRemoteControl(name string, on bool) error {
	if _, err := s.Get(name); err != nil {
		return err
	}
	text := "off\n"
	if on {
		text = "on\n"
	}
	return writeAtomic(filepath.Join(s.Dir, name), remoteControlFile, text)
}

// motionPath is the motion file. It sits beside the projects folder, so no
// project name can collide with it.
func (s *Store) motionPath() string {
	return filepath.Join(filepath.Dir(s.Dir), motionFile)
}

// Motion reports whether characters may animate. Only the text "off" turns it
// off. A missing or unreadable file, or any other text, means on.
func (s *Store) Motion() bool {
	data, err := os.ReadFile(s.motionPath())
	return err != nil || strings.TrimSpace(string(data)) != "off"
}

// SetMotion writes "on" or "off" to the motion file.
func (s *Store) SetMotion(on bool) error {
	text := "off\n"
	if on {
		text = "on\n"
	}
	dir := filepath.Dir(s.motionPath())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return writeAtomic(dir, motionFile, text)
}

// notifyPath is the notify file. It sits beside the motion file.
func (s *Store) notifyPath() string {
	return filepath.Join(filepath.Dir(s.Dir), notifyFile)
}

// Notify reports whether the TUI may send a notification. Only the text "off"
// turns it off. A missing or unreadable file, or any other text, means on.
func (s *Store) Notify() bool {
	data, err := os.ReadFile(s.notifyPath())
	return err != nil || strings.TrimSpace(string(data)) != "off"
}

// SetNotify writes "on" or "off" to the notify file.
func (s *Store) SetNotify(on bool) error {
	text := "off\n"
	if on {
		text = "on\n"
	}
	dir := filepath.Dir(s.notifyPath())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return writeAtomic(dir, notifyFile, text)
}

// writeAtomic writes text to dir/name through a temporary file and a rename,
// and keeps the file private to the user.
func writeAtomic(dir, name, text string) error {
	return writeAtomicFrom(dir, "."+name+"-*", filepath.Join(dir, name), text)
}

// writeAtomicFrom is writeAtomic with the temporary file in tmpDir, which must
// share a file system with dest.
func writeAtomicFrom(tmpDir, pattern, dest, text string) error {
	tmp, err := os.CreateTemp(tmpDir, pattern)
	if err != nil {
		return err
	}
	_, werr := tmp.WriteString(text)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Chmod(tmp.Name(), 0o600)
	}
	if werr == nil {
		werr = os.Rename(tmp.Name(), dest)
	}
	if werr != nil {
		_ = os.Remove(tmp.Name())
	}
	return werr
}

// ByPath returns the project whose folder is path. It compares the given and
// the resolved form of both paths. The bool is false when no project matches.
func (s *Store) ByPath(path string) (Project, bool, error) {
	list, err := s.List()
	if err != nil {
		return Project{}, false, err
	}
	want := pathForms(path)
	for _, p := range list {
		for _, f := range pathForms(p.Path) {
			for _, w := range want {
				if f == w {
					return p, true, nil
				}
			}
		}
	}
	return Project{}, false, nil
}

// pathForms returns the cleaned path and, when it resolves, its real path.
func pathForms(path string) []string {
	forms := []string{filepath.Clean(path)}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		forms = append(forms, resolved)
	}
	return forms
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

// Rename moves the project folder from oldName to newName in place. It keeps the path
// and the Remote Control setting. It fails with ErrInvalidName for a bad name,
// ErrNotFound when oldName does not exist, and ErrExists when newName exists, and it
// changes nothing on an error.
func (s *Store) Rename(oldName, newName string) error {
	from, err := s.folder(oldName)
	if err != nil {
		return err
	}
	to, err := s.folder(newName)
	if err != nil {
		return err
	}
	if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %q", ErrNotFound, oldName)
	}
	if _, err := os.Stat(to); err == nil {
		return fmt.Errorf("%w: %q", ErrExists, newName)
	}
	updateGroups, err := s.groupUpdate(from, newName)
	if err != nil {
		return err
	}
	if err := os.Rename(from, to); err != nil {
		return err
	}
	return updateGroups()
}

// Remove deletes the project folder and drops it from every group. It never touches the project's own folder.
func (s *Store) Remove(name string) error {
	dir, err := s.folder(name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %q", ErrNotFound, name)
	}
	updateGroups, err := s.groupUpdate(dir, "")
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return updateGroups()
}
