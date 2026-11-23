package resume

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Session is one past session that the list found.
type Session struct {
	// ID is the session id.
	ID string `json:"id"`
	// Title is the session title. It can be empty.
	Title string `json:"title"`
	// CWD is the folder that the session ran in.
	CWD string `json:"cwd"`
	// LastActive is the last write time of the transcript.
	LastActive time.Time `json:"lastActive"`
}

// DefaultRoot returns the folder that holds the project folders of Claude Code.
// CLAUDE_CONFIG_DIR moves it, as it moves Claude Code itself.
func DefaultRoot() string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "projects")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".claude", "projects")
	}
	return filepath.Join(home, ".claude", "projects")
}

// ListSessions returns the past sessions whose records name repo as their
// folder, newest first. It skips -p runs, empty transcripts, and files with no
// folder. A missing root gives an empty list.
func ListSessions(root, repo string) ([]Session, error) {
	projects, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	want := canonical(repo)
	seen := map[string]string{}
	var out []Session
	for _, p := range projects {
		if !p.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(root, p.Name()))
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".jsonl") {
				continue
			}
			t, err := ReadTranscript(filepath.Join(root, p.Name(), f.Name()))
			if err != nil || t.CWD == "" || t.ID == "" || !t.Interactive() {
				continue
			}
			cwd, ok := seen[t.CWD]
			if !ok {
				cwd = canonical(t.CWD)
				seen[t.CWD] = cwd
			}
			if cwd != want {
				continue
			}
			out = append(out, Session{ID: t.ID, Title: t.Title, CWD: t.CWD, LastActive: t.ModTime})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].LastActive.Equal(out[j].LastActive) {
			return out[i].LastActive.After(out[j].LastActive)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// canonical cleans a path and follows its symbolic links when the path exists.
func canonical(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}
