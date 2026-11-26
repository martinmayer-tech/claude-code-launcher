package install

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// Probe statuses.
const (
	StatusOK   = "ok"
	StatusFail = "fail"
)

// FixAutomation tells the human how to grant the Automation permission.
const FixAutomation = "Allow ccl to control Terminal in System Settings > Privacy & Security > Automation"

const (
	maxResultBytes = 4096
	maxDetailChars = 200
)

// ProbeResult is what one probe reports.
type ProbeResult struct {
	Status string `json:"status"`
	Detail string `json:"detail"`
	Fix    string `json:"fix"`
}

// Prober tests the Automation grant from one context.
type Prober interface {
	// Name is the doctor check name.
	Name() string
	Probe(ctx context.Context) ProbeResult
}

// ProbeDir returns the folder that holds probe files.
func ProbeDir(dataDir string) string { return filepath.Join(dataDir, "probe") }

// CheckOut accepts only a .json file directly inside the probe folder.
func CheckOut(dataDir, out string) error {
	dir := ProbeDir(dataDir)
	if !filepath.IsAbs(out) || filepath.Dir(out) != dir || filepath.Ext(out) != ".json" || filepath.Base(out) == ".json" {
		return fmt.Errorf("install: --out must name a .json file inside %s", dir)
	}
	return nil
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxDetailChars {
		return string(r[:maxDetailChars])
	}
	return s
}

// WriteResult writes r to path through a temp file and a rename, with mode 0600.
// It creates the folder with mode 0700.
func WriteResult(path string, r ProbeResult) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".probe-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(body)
	err = errors.Join(werr, tmp.Close(), os.Chmod(name, 0o600))
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		_ = os.Remove(name)
	}
	return err
}

// ReadResult reads one result file. It refuses a file over 4 KiB and any
// status other than ok and fail.
func ReadResult(path string) (ProbeResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return ProbeResult{}, err
	}
	defer func() { _ = f.Close() }()
	body, err := io.ReadAll(io.LimitReader(f, maxResultBytes+1))
	if err != nil {
		return ProbeResult{}, err
	}
	if len(body) > maxResultBytes {
		return ProbeResult{}, fmt.Errorf("install: probe file %s is over %d bytes", path, maxResultBytes)
	}
	var r ProbeResult
	if err := json.Unmarshal(body, &r); err != nil {
		return ProbeResult{}, fmt.Errorf("install: probe file %s: %w", path, err)
	}
	if r.Status != StatusOK && r.Status != StatusFail {
		return ProbeResult{}, fmt.Errorf("install: probe file %s holds the status %q", path, r.Status)
	}
	return r, nil
}

// RunTerminalProbe lists the Terminal windows and writes the result to out.
// It returns an error only when it cannot write the file.
func RunTerminalProbe(ctx context.Context, l terminal.Lister, out string) error {
	r := ProbeResult{Status: StatusOK, Detail: "Terminal answered a window list"}
	if _, err := l.List(ctx); err != nil {
		r = ProbeResult{Status: StatusFail, Detail: clip(err.Error()), Fix: fixFor(err)}
	}
	return WriteResult(out, r)
}

func fixFor(err error) string {
	if errors.Is(err, terminal.ErrPermission) {
		return FixAutomation
	}
	if errors.Is(err, terminal.ErrTimeout) {
		return "Terminal timed out. Either the Automation grant is denied or Terminal is busy. " + FixAutomation + ", close extra Terminal windows, then run ccl doctor again"
	}
	if strings.Contains(err.Error(), "unexpected osascript output") {
		return "Terminal returned output that ccl can't read. Read the detail above for the raw output, then run ccl doctor again"
	}
	return "Read the detail above for the cause, then run ccl doctor again"
}

// Env holds what every probe shares.
type Env struct {
	// DataDir is the ccl data folder.
	DataDir string
	// Exe is the absolute path of the installed ccl binary.
	Exe string
	// Timeout bounds the wait for a result file. It defaults to 30 seconds.
	Timeout time.Duration
	// Interval is the pause between two reads. It defaults to one second.
	Interval time.Duration
	// Sleep pauses between reads. It defaults to time.Sleep.
	Sleep func(time.Duration)
	// NewID names the probe file. It defaults to 16 random hex digits.
	NewID func() string
}

func (e Env) timeout() time.Duration {
	if e.Timeout > 0 {
		return e.Timeout
	}
	return 30 * time.Second
}

func (e Env) interval() time.Duration {
	if e.Interval > 0 {
		return e.Interval
	}
	return time.Second
}

func (e Env) newID() string {
	if e.NewID != nil {
		return e.NewID()
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("install: no random source: " + err.Error())
	}
	return fmt.Sprintf("%x", b)
}

func (e Env) pause() {
	if e.Sleep != nil {
		e.Sleep(e.interval())
		return
	}
	time.Sleep(e.interval())
}

// resultPath returns a fresh result file path in the probe folder.
func (e Env) resultPath() string { return filepath.Join(ProbeDir(e.DataDir), e.newID()+".json") }

// wait reads path until a valid result appears or the timeout passes.
func (e Env) wait(path string) (ProbeResult, bool) {
	for i := 0; i <= int(e.timeout()/e.interval()); i++ {
		if r, err := ReadResult(path); err == nil {
			return r, true
		}
		e.pause()
	}
	return ProbeResult{}, false
}

func timedOut(context, fix string) ProbeResult {
	return ProbeResult{Status: StatusFail, Detail: "no answer from " + context, Fix: fix}
}

const promptFix = "Click Allow if macOS asks ccl to control Terminal, then run ccl doctor again"
