package registry

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// file is the JSON shape of sessions.json.
type file struct {
	SchemaVersion int     `json:"schemaVersion"`
	Sessions      []Entry `json:"sessions"`
}

func (f *file) find(name string) int {
	for i, e := range f.Sessions {
		if e.Name == name {
			return i
		}
	}
	return -1
}

// read loads the file. The rename in write is atomic, so read needs no lock.
func (r *Registry) read() (*file, error) {
	b, err := os.ReadFile(filepath.Join(r.dir, fileName))
	if errors.Is(err, os.ErrNotExist) {
		return &file{SchemaVersion: SchemaVersion, Sessions: []Entry{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("registry: %s is not valid JSON: %w", fileName, err)
	}
	if f.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("%w: file has %d, this ccl reads %d", ErrSchemaVersion, f.SchemaVersion, SchemaVersion)
	}
	if f.Sessions == nil {
		f.Sessions = []Entry{}
	}
	return &f, nil
}

// change runs fn under the exclusive lock on freshly read state. It writes the
// result when fn reports a change and returns no error.
func (r *Registry) change(fn func(*file) (bool, error)) error {
	if err := r.ensureDir(); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(r.dir, lockName), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer func() { _ = syscall.Flock(int(lock.Fd()), syscall.LOCK_UN) }()

	f, err := r.read()
	if err != nil {
		return err
	}
	changed, err := fn(f)
	if err != nil || !changed {
		return err
	}
	return r.write(f)
}

func (r *Registry) ensureDir() error {
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		return err
	}
	return os.Chmod(r.dir, 0o700)
}

// write replaces sessions.json through a temp file, fsync, and rename.
func (r *Registry) write(f *file) (err error) {
	f.SchemaVersion = SchemaVersion
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}
	tmp := filepath.Join(r.dir, fileName+".tmp-"+hex.EncodeToString(suffix))
	t, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp)
		}
	}()
	if _, err = t.Write(append(b, '\n')); err != nil {
		_ = t.Close()
		return err
	}
	if err = t.Sync(); err != nil {
		_ = t.Close()
		return err
	}
	if err = t.Close(); err != nil {
		return err
	}
	if r.beforeRename != nil {
		if err = r.beforeRename(); err != nil {
			return err
		}
	}
	if err = os.Rename(tmp, filepath.Join(r.dir, fileName)); err != nil {
		return err
	}
	return syncDir(r.dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()
	return d.Sync()
}
