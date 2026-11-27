package projects

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrNotTrusted means the trust check failed. Its message names the folder,
// or the file and the key that the check looked for.
var ErrNotTrusted = errors.New("folder is not trusted by Claude Code")

const (
	projectsKey = "projects"
	trustKey    = "hasTrustDialogAccepted"
)

// ClaudeJSONPath returns the Claude Code state file for a home folder.
func ClaudeJSONPath(home string) string {
	return filepath.Join(home, ".claude.json")
}

// CheckTrusted passes only when the folder's own entry under "projects" in the
// Claude Code state file at claudeJSON has hasTrustDialogAccepted set to true.
// A trusted parent folder does not count. A missing file, key, or flag fails
// closed. CheckTrusted reads the file and never writes it.
func CheckTrusted(claudeJSON, folder string) error {
	data, err := os.ReadFile(claudeJSON)
	if err != nil {
		return fmt.Errorf("%w: cannot read %s (looked for the key %q): %w", ErrNotTrusted, claudeJSON, projectsKey, err)
	}
	var doc struct {
		Projects map[string]json.RawMessage `json:"projects"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("%w: cannot parse %s (looked for the key %q): %w", ErrNotTrusted, claudeJSON, projectsKey, err)
	}
	if doc.Projects == nil {
		return fmt.Errorf("%w: %s has no %q key", ErrNotTrusted, claudeJSON, projectsKey)
	}
	candidates := []string{filepath.Clean(folder)}
	if resolved, err := filepath.EvalSymlinks(folder); err == nil && resolved != candidates[0] {
		candidates = append(candidates, resolved)
	}
	for _, c := range candidates {
		raw, ok := doc.Projects[c]
		if !ok {
			continue
		}
		var entry struct {
			Trusted *bool `json:"hasTrustDialogAccepted"`
		}
		if json.Unmarshal(raw, &entry) == nil && entry.Trusted != nil && *entry.Trusted {
			return nil
		}
	}
	return fmt.Errorf("%w: %s has no entry for %s under %q with %s set to true", ErrNotTrusted, claudeJSON, folder, projectsKey, trustKey)
}
