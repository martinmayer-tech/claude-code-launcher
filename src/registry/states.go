package registry

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// SessionStateReader reports the status that Claude Code gives each live
// session, keyed by session id. The registry only reads it.
type SessionStateReader interface {
	States() (map[string]string, error)
}

// fileStates reads the files that Claude Code writes at
// ~/.claude/sessions/{pid}.json. It decodes only sessionId and status, so no
// other field of those files reaches the registry.
type fileStates struct {
	dir string
}

// ClaudeSessionStates returns a reader over ~/.claude/sessions. A missing
// home folder gives a reader that reports no state.
func ClaudeSessionStates() SessionStateReader {
	home, err := os.UserHomeDir()
	if err != nil {
		return fileStates{}
	}
	return fileStates{dir: filepath.Join(home, ".claude", "sessions")}
}

func (f fileStates) States() (map[string]string, error) {
	out := map[string]string{}
	if f.dir == "" {
		return out, nil
	}
	items, err := os.ReadDir(f.dir)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.IsDir() || !strings.HasSuffix(it.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(f.dir, it.Name()))
		if err != nil {
			continue
		}
		var s struct {
			SessionID string `json:"sessionId"`
			Status    string `json:"status"`
		}
		if json.Unmarshal(b, &s) != nil || s.SessionID == "" {
			continue
		}
		out[s.SessionID] = s.Status
	}
	return out, nil
}
