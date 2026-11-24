// Package resume reads Claude Code transcripts, lists the past sessions of a
// repo, and reopens one in a Terminal window with Remote Control on.
package resume

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// windowSize is how many bytes the reader takes from each end of a file.
const windowSize = 64 << 10

// maxTitleLen caps a title built from a prompt, in characters.
const maxTitleLen = 80

// nonInteractiveEntrypoint marks a claude -p run.
const nonInteractiveEntrypoint = "sdk-cli"

var idPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// Transcript holds what the reader found in one transcript file.
type Transcript struct {
	// Path is the transcript file.
	Path string
	// ID is the session id.
	ID string
	// CWD is the working folder that the records name.
	CWD string
	// Entrypoint names how the session started, as in cli or sdk-cli.
	Entrypoint string
	// Title is the custom title, the AI title, or a prompt preview.
	Title string
	// ModTime is the last write time of the file.
	ModTime time.Time
}

// Interactive reports whether a person ran the session. A -p run is not.
func (t Transcript) Interactive() bool {
	return t.Entrypoint != nonInteractiveEntrypoint
}

// record is the part of one transcript line that the reader uses.
type record struct {
	Type        string `json:"type"`
	CWD         string `json:"cwd"`
	SessionID   string `json:"sessionId"`
	Entrypoint  string `json:"entrypoint"`
	CustomTitle string `json:"customTitle"`
	AITitle     string `json:"aiTitle"`
	LastPrompt  string `json:"lastPrompt"`
}

// conversationTypes are the record types that carry the folder and the id.
var conversationTypes = map[string]bool{
	"user": true, "assistant": true, "system": true, "attachment": true,
}

// ReadTranscript reads the head and the tail of a transcript file. It skips
// partial lines, malformed lines, and unknown record types, and it never
// panics on bad content.
func ReadTranscript(path string) (Transcript, error) {
	f, err := os.Open(path)
	if err != nil {
		return Transcript{}, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return Transcript{}, err
	}
	t, err := readTranscript(f, info.Size(), path)
	t.ModTime = info.ModTime()
	return t, err
}

// readTranscript reads size bytes of r from the head and the tail only.
func readTranscript(r io.ReaderAt, size int64, path string) (Transcript, error) {
	t := Transcript{Path: path}
	var titles titleSet
	if size <= 0 {
		t.ID = idFromPath(path)
		return t, nil
	}
	if size <= 2*windowSize {
		all, err := readRange(r, 0, size)
		if err != nil {
			return t, err
		}
		absorb(&t, &titles, all)
	} else {
		head, err := readRange(r, 0, windowSize)
		if err != nil {
			return t, err
		}
		absorb(&t, &titles, dropPartialTail(head))
		tail, err := readRange(r, size-windowSize, windowSize)
		if err != nil {
			return t, err
		}
		absorb(&t, &titles, dropPartialHead(tail))
	}
	t.Title = titles.best()
	if id := idFromPath(path); idPattern.MatchString(id) {
		t.ID = id
	} else if t.ID == "" || !idPattern.MatchString(t.ID) {
		t.ID = ""
	}
	return t, nil
}

func readRange(r io.ReaderAt, off, n int64) ([]byte, error) {
	buf := make([]byte, n)
	got, err := r.ReadAt(buf, off)
	if err != nil && err != io.EOF {
		return nil, err
	}
	return buf[:got], nil
}

// dropPartialTail removes the bytes after the last newline.
func dropPartialTail(b []byte) []byte {
	i := bytes.LastIndexByte(b, '\n')
	if i < 0 {
		return nil
	}
	return b[:i+1]
}

// dropPartialHead removes the bytes up to and including the first newline.
func dropPartialHead(b []byte) []byte {
	i := bytes.IndexByte(b, '\n')
	if i < 0 {
		return nil
	}
	return b[i+1:]
}

func idFromPath(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".jsonl")
}

// titleSet keeps the latest title of each kind.
type titleSet struct{ custom, ai, prompt string }

func (s *titleSet) best() string {
	switch {
	case s.custom != "":
		return s.custom
	case s.ai != "":
		return s.ai
	default:
		return s.prompt
	}
}

// absorb parses each complete line of chunk and folds it into t and titles.
func absorb(t *Transcript, titles *titleSet, chunk []byte) {
	for _, line := range bytes.Split(chunk, []byte{'\n'}) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var rec record
		if json.Unmarshal(line, &rec) != nil {
			continue
		}
		switch {
		case rec.Type == "custom-title":
			if v := cleanTitle(rec.CustomTitle); v != "" {
				titles.custom = v
			}
		case rec.Type == "ai-title":
			if v := cleanTitle(rec.AITitle); v != "" {
				titles.ai = v
			}
		case rec.Type == "last-prompt":
			if v := cleanTitle(rec.LastPrompt); v != "" {
				titles.prompt = v
			}
		case conversationTypes[rec.Type]:
			if t.CWD == "" {
				t.CWD = rec.CWD
			}
			if t.ID == "" {
				t.ID = rec.SessionID
			}
			if t.Entrypoint == "" {
				t.Entrypoint = rec.Entrypoint
			}
		}
	}
}

// cleanTitle joins the lines of s, squeezes spaces, and cuts it to 80 characters.
func cleanTitle(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) <= maxTitleLen {
		return s
	}
	return string(runes[:maxTitleLen-3]) + "..."
}
