package hub

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

const (
	healthFile = "hub-health.json"
	// healthSchema is the only hub-health.json schema this package reads or writes.
	healthSchema = 1
	// maxHealthBytes caps the health file that readHealth reads.
	maxHealthBytes = 64 << 10
)

// The two states of the hub.
const (
	StateOK = "ok"
	// StateStopped means the supervisor gave up after maxStarts failed starts.
	// Only ClearStopped ends it.
	StateStopped = "stopped"
)

// stoppedDetail is the text that the file holds in the stopped state.
const stoppedDetail = "hub supervisor stopped after 3 failed starts: run ccl hub start"

// Health is the JSON shape of hub-health.json. It holds no token and no URL.
type Health struct {
	SchemaVersion int       `json:"schemaVersion"`
	State         string    `json:"state"`
	Detail        string    `json:"detail"`
	UpdatedAt     time.Time `json:"updatedAt"`
	// Starts holds the times of recent starts, oldest first.
	Starts []time.Time `json:"starts"`
}

// readHealth reads hub-health.json in dir. A missing, unreadable, oversized,
// or foreign-version file counts as an empty history.
func readHealth(dir string) Health {
	f, err := os.Open(filepath.Join(dir, healthFile))
	if err != nil {
		return Health{}
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, maxHealthBytes+1))
	if err != nil || len(b) > maxHealthBytes {
		return Health{}
	}
	var h Health
	if err := json.Unmarshal(b, &h); err != nil || h.SchemaVersion != healthSchema {
		return Health{}
	}
	return h
}

// writeHealth writes hub-health.json in dir through a temp file and a rename.
func writeHealth(dir string, h *Health, now time.Time) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	h.SchemaVersion = healthSchema
	h.UpdatedAt = now.UTC()
	if h.Starts == nil {
		h.Starts = []time.Time{}
	}
	b, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, healthFile+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr, os.Chmod(name, 0o600)); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, filepath.Join(dir, healthFile)); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

// recent returns the starts that fall inside the window that ends at now.
func recent(starts []time.Time, now time.Time, window time.Duration) []time.Time {
	out := []time.Time{}
	for _, s := range starts {
		if now.Sub(s) < window && !s.After(now) {
			out = append(out, s)
		}
	}
	return out
}

// ClearStopped resets a stopped state in dir to ok and drops the start
// history. It leaves any other state alone. A missing file counts as no state.
func ClearStopped(dir string) error {
	h := readHealth(dir)
	if h.State != StateStopped {
		return nil
	}
	h.State, h.Detail, h.Starts = StateOK, "", nil
	return writeHealth(dir, &h, time.Now())
}
