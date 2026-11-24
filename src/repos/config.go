package repos

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// schemaVersion is the only config schema version this build reads.
	schemaVersion = 1
	// rootsEnv holds colon-separated roots. It overrides the config.
	rootsEnv = "CCL_ROOTS"
	// defaultRoot is the root under the home folder when nothing else is set.
	defaultRoot = "d"
)

// Config is the content of the repo config file.
type Config struct {
	SchemaVersion int               `json:"schemaVersion"`
	Roots         []string          `json:"roots,omitempty"`
	Aliases       map[string]string `json:"aliases,omitempty"`
}

// ConfigPath returns the config file path for a home folder.
func ConfigPath(home string) string {
	return filepath.Join(home, ".ccl", "repos.json")
}

// Load reads the config file at path. A missing file gives an empty Config.
// Any other failure returns an error that names the file.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.SchemaVersion != schemaVersion {
		return Config{}, fmt.Errorf("%s: schemaVersion %d is not supported, want %d", path, cfg.SchemaVersion, schemaVersion)
	}
	for _, r := range cfg.Roots {
		if !isAbsOrHome(r) {
			return Config{}, fmt.Errorf("%s: root %q must be an absolute path or start with ~/", path, r)
		}
	}
	for name, target := range cfg.Aliases {
		if !ValidName(name) {
			return Config{}, fmt.Errorf("%s: alias name %q does not match the name rule", path, name)
		}
		if !isAbsOrHome(target) {
			return Config{}, fmt.Errorf("%s: alias %q path %q must be an absolute path or start with ~/", path, name, target)
		}
	}
	return cfg, nil
}

func isAbsOrHome(p string) bool {
	return filepath.IsAbs(p) || p == "~" || strings.HasPrefix(p, "~/")
}

// expand turns a leading ~ into the home folder.
func expand(p, home string) string {
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

// Roots returns the roots to scan. CCL_ROOTS wins, then cfg.Roots, then
// {home}/d. env reads one environment variable.
func Roots(cfg Config, env func(string) string, home string) []string {
	var raw []string
	for _, p := range strings.Split(env(rootsEnv), ":") {
		if p != "" {
			raw = append(raw, p)
		}
	}
	if len(raw) == 0 {
		raw = cfg.Roots
	}
	if len(raw) == 0 {
		raw = []string{filepath.Join(home, defaultRoot)}
	}
	roots := make([]string, len(raw))
	for i, r := range raw {
		roots[i] = expand(r, home)
	}
	return roots
}
