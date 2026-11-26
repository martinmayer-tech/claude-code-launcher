package lifecycle

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	updateFile = "update.json"
	// maxDetail caps the detail text that the job writes.
	maxDetail = 4096
	// maxVersion caps a version string.
	maxVersion = 64
)

// StatusPath returns the path of the status file in dir. The hub wiring calls
// it, so the reader and the writer share one name.
func StatusPath(dir string) string { return filepath.Join(dir, updateFile) }

// Kind names the job: an update runs the upgrade, a restart does not.
type Kind string

// The two job kinds.
const (
	KindUpdate  Kind = "update"
	KindRestart Kind = "restart"
)

// Outcome is the result of the upgrade step.
type Outcome string

// The six outcomes.
const (
	OutcomeUpgraded     Outcome = "upgraded"
	OutcomeUnchanged    Outcome = "unchanged"
	OutcomeFailed       Outcome = "failed"
	OutcomeTimeout      Outcome = "timeout"
	OutcomeNotInstalled Outcome = "not-installed"
	OutcomeRestarted    Outcome = "restarted"
)

// RunState is the progress of the update job.
type RunState string

// The two run states.
const (
	StatusRunning RunState = "running"
	StatusDone    RunState = "done"
)

// Status is the JSON shape of update.json. It holds no token and no URL.
type Status struct {
	SchemaVersion int        `json:"schemaVersion"`
	ID            string     `json:"id"`
	Kind          Kind       `json:"kind"`
	State         RunState   `json:"state"`
	Outcome       Outcome    `json:"outcome"`
	Cask          string     `json:"cask"`
	VersionBefore string     `json:"versionBefore"`
	VersionAfter  string     `json:"versionAfter"`
	StartedAt     time.Time  `json:"startedAt"`
	FinishedAt    *time.Time `json:"finishedAt"`
	Detail        string     `json:"detail"`
}

// writeStatus stamps the schema version and writes update.json atomically.
func writeStatus(dir string, now func() time.Time, st *Status) error {
	st.SchemaVersion = SchemaVersion
	if st.StartedAt.IsZero() {
		st.StartedAt = now().UTC()
	}
	if st.State == StatusDone && st.FinishedAt == nil {
		t := now().UTC()
		st.FinishedAt = &t
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(dir, updateFile, b, nil)
}

// ReadStatus reads update.json. It reports false when no file exists.
func ReadStatus(dir string) (Status, bool, error) {
	b, err := os.ReadFile(StatusPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return Status{}, false, nil
	}
	if err != nil {
		return Status{}, false, err
	}
	var st Status
	if err := json.Unmarshal(b, &st); err != nil {
		return Status{}, false, fmt.Errorf("lifecycle: %s is not valid JSON: %w", updateFile, err)
	}
	if st.SchemaVersion != SchemaVersion {
		return Status{}, false, fmt.Errorf("%w: %d", ErrSchemaVersion, st.SchemaVersion)
	}
	return st, true, nil
}

// scrub cuts process output to maxDetail bytes and drops each line that holds
// "http" in any case, so a Remote Control URL never reaches a file.
func scrub(s string) string {
	var keep []string
	for _, line := range strings.Split(s, "\n") {
		if strings.Contains(strings.ToLower(line), "http") {
			continue
		}
		keep = append(keep, line)
	}
	out := strings.TrimSpace(strings.Join(keep, "\n"))
	if len(out) > maxDetail {
		out = out[:maxDetail]
	}
	return out
}

// cleanVersion keeps the first line of version output, up to maxVersion
// characters. It returns an empty string for a line that holds a URL.
func cleanVersion(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	line = strings.TrimSpace(line)
	if strings.Contains(strings.ToLower(line), "http") {
		return ""
	}
	if len(line) > maxVersion {
		line = line[:maxVersion]
	}
	return line
}
