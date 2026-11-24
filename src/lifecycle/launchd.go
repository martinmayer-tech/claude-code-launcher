package lifecycle

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	labelPrefix = "com.ccl.job."
	launchctl   = "/bin/launchctl"
)

var idPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// ValidID reports whether s is a job id: 16 lowercase hex digits.
func ValidID(s string) bool { return idPattern.MatchString(s) }

// Launcher writes the plist for one job and loads it into launchd.
type Launcher struct {
	// Dir is the folder that holds job.json. jobs/ and logs/ sit beneath it.
	Dir string
	// Exe is the absolute path of the ccl binary the job runs.
	Exe string
	// UID is the user id for the gui/{uid} domain.
	UID int
	// Home and Path become the HOME and PATH of the job.
	Home, Path string
	Runner     Runner
	// Rand is the id source. It defaults to crypto/rand.
	Rand io.Reader
	Now  func() time.Time
}

// Start refuses while a job is open, writes the plist, runs launchctl
// bootstrap, and returns the job id. It waits for nothing else.
func (l *Launcher) Start(ctx context.Context, kind Kind) (string, error) {
	if kind != KindUpdate && kind != KindRestart {
		return "", fmt.Errorf("lifecycle: unknown job kind %q", kind)
	}
	if !filepath.IsAbs(l.Exe) || !filepath.IsAbs(l.Dir) {
		return "", fmt.Errorf("lifecycle: the executable and the data folder need absolute paths")
	}
	now := l.Now
	if now == nil {
		now = time.Now
	}
	f, ok, err := store{dir: l.Dir, now: now}.load()
	if err != nil {
		return "", err
	}
	if ok && f.Phase != PhaseDone {
		return "", ErrJobOpen
	}
	id, err := l.newID()
	if err != nil {
		return "", err
	}
	jobs, logs := filepath.Join(l.Dir, "jobs"), filepath.Join(l.Dir, "logs")
	for _, d := range []string{logs, jobs} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return "", err
		}
	}
	plist := filepath.Join(jobs, id+".plist")
	body := renderPlist(id, kind, l.Exe, l.Path, l.Home, filepath.Join(logs, id+".log"))
	if err := writeAtomic(jobs, id+".plist", body, nil); err != nil {
		return "", err
	}
	out, err := l.Runner.Run(ctx, Cmd{Path: launchctl, Args: []string{"bootstrap", fmt.Sprintf("gui/%d", l.UID), plist}})
	if err != nil {
		return "", fmt.Errorf("lifecycle: launchctl bootstrap failed: %w: %s", err, strings.TrimSpace(out))
	}
	return id, nil
}

func (l *Launcher) newID() (string, error) {
	src := l.Rand
	if src == nil {
		src = rand.Reader
	}
	b := make([]byte, 8)
	if _, err := io.ReadFull(src, b); err != nil {
		return "", fmt.Errorf("lifecycle: could not make a job id: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// Bootout unloads the job from launchd. It ignores a failure, because the job
// has already written its final status. A malformed id runs nothing.
func Bootout(ctx context.Context, r Runner, uid int, id string) {
	if !ValidID(id) {
		return
	}
	_, _ = r.Run(ctx, Cmd{Path: launchctl, Args: []string{"bootout", fmt.Sprintf("gui/%d/%s%s", uid, labelPrefix, id)}})
}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func renderPlist(id string, kind Kind, exe, path, home, logFile string) []byte {
	var b bytes.Buffer
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	w("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	w("<plist version=\"1.0\">\n<dict>\n")
	w("\t<key>Label</key>\n\t<string>%s</string>\n", esc(labelPrefix+id))
	w("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, a := range []string{exe, "job-run", string(kind), id} {
		w("\t\t<string>%s</string>\n", esc(a))
	}
	w("\t</array>\n")
	w("\t<key>EnvironmentVariables</key>\n\t<dict>\n")
	w("\t\t<key>PATH</key>\n\t\t<string>%s</string>\n", esc(path))
	w("\t\t<key>HOME</key>\n\t\t<string>%s</string>\n", esc(home))
	w("\t</dict>\n")
	w("\t<key>RunAtLoad</key>\n\t<true/>\n")
	w("\t<key>StandardOutPath</key>\n\t<string>%s</string>\n", esc(logFile))
	w("\t<key>StandardErrorPath</key>\n\t<string>%s</string>\n", esc(logFile))
	w("</dict>\n</plist>\n")
	return b.Bytes()
}
