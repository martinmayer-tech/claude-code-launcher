package repos

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Repo is one git repo in the catalogue.
type Repo struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// isGitRepo reports whether dir is a folder that holds .git as a folder or a file.
func isGitRepo(dir string) bool {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return false
	}
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

// Scan lists the git repos directly under each root, plus each alias whose
// target is a git repo. A missing root adds nothing. Scan drops a repeated
// name and path pair and sorts the result by name, then by path. A repo that
// an alias also names appears under both names.
func Scan(roots []string, aliases map[string]string) ([]Repo, error) {
	seen := map[Repo]bool{}
	var out []Repo
	add := func(name, path string) {
		r := Repo{Name: name, Path: path}
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("scan %s: %w", root, err)
		}
		for _, e := range entries {
			path := filepath.Join(root, e.Name())
			if ValidName(e.Name()) && isGitRepo(path) {
				add(e.Name(), path)
			}
		}
	}
	for name, target := range aliases {
		if isGitRepo(target) {
			add(name, target)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

// List applies the roots rule to cfg, expands each alias
// path, and scans. It returns the roots it used and the repos it found.
func List(cfg Config, env func(string) string, home string) ([]string, []Repo, error) {
	roots := Roots(cfg, env, home)
	aliases := make(map[string]string, len(cfg.Aliases))
	for name, target := range cfg.Aliases {
		aliases[name] = expand(target, home)
	}
	list, err := Scan(roots, aliases)
	return roots, list, err
}
