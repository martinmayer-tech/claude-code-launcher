package hub

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
)

const (
	// AgentLabel is the launchd label of the supervisor agent.
	AgentLabel = "com.ccl.hub-supervisor"
	// agentInterval is the seconds between two timer runs.
	agentInterval = 60
	launchctl     = "/bin/launchctl"
)

// Agent writes and loads the login launch agent that runs ccl hub ensure.
// Every field except Runner is required.
type Agent struct {
	// Dir is the LaunchAgents folder.
	Dir string
	// Exe is the absolute path of the ccl binary the agent runs.
	Exe string
	// LogFile receives the output of each run.
	LogFile string
	// UID is the user id for the gui/{uid} domain.
	UID int
	// Home and Path become the HOME and PATH of the agent.
	Home, Path string
	Runner     lifecycle.Runner
}

// PlistPath returns the path of the agent plist.
func (a *Agent) PlistPath() string { return filepath.Join(a.Dir, AgentLabel+".plist") }

func (a *Agent) domain() string { return fmt.Sprintf("gui/%d", a.UID) }

// Install writes the plist, unloads a loaded copy, and loads the new one. It
// checks every path before it writes. It ignores a bootout failure and returns
// a bootstrap failure.
func (a *Agent) Install(ctx context.Context) error {
	for name, p := range map[string]string{"executable": a.Exe, "agent folder": a.Dir, "log file": a.LogFile} {
		if !filepath.IsAbs(p) {
			return fmt.Errorf("hub: the %s needs an absolute path", name)
		}
	}
	if err := os.MkdirAll(filepath.Dir(a.LogFile), 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(a.Dir, 0o755); err != nil { //nolint:gosec // LaunchAgents is a shared 0755 folder
		return err
	}
	if err := writePlist(a.PlistPath(), a.render()); err != nil {
		return err
	}
	a.bootout(ctx)
	out, err := a.Runner.Run(ctx, lifecycle.Cmd{Path: launchctl, Args: []string{"bootstrap", a.domain(), a.PlistPath()}})
	if err != nil {
		return fmt.Errorf("hub: launchctl bootstrap failed: %w: %s", err, strings.TrimSpace(out))
	}
	return nil
}

// Remove unloads the agent and deletes the plist. A missing plist and a
// bootout failure are not errors.
func (a *Agent) Remove(ctx context.Context) error {
	a.bootout(ctx)
	if err := os.Remove(a.PlistPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (a *Agent) bootout(ctx context.Context) {
	_, _ = a.Runner.Run(ctx, lifecycle.Cmd{Path: launchctl, Args: []string{"bootout", a.domain() + "/" + AgentLabel}})
}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func (a *Agent) render() []byte {
	var b bytes.Buffer
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	w("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	w("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	w("<plist version=\"1.0\">\n<dict>\n")
	w("\t<key>Label</key>\n\t<string>%s</string>\n", esc(AgentLabel))
	w("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, arg := range []string{a.Exe, "hub", "ensure"} {
		w("\t\t<string>%s</string>\n", esc(arg))
	}
	w("\t</array>\n")
	w("\t<key>EnvironmentVariables</key>\n\t<dict>\n")
	w("\t\t<key>PATH</key>\n\t\t<string>%s</string>\n", esc(a.Path))
	w("\t\t<key>HOME</key>\n\t\t<string>%s</string>\n", esc(a.Home))
	w("\t</dict>\n")
	w("\t<key>RunAtLoad</key>\n\t<true/>\n")
	w("\t<key>StartInterval</key>\n\t<integer>%d</integer>\n", agentInterval)
	w("\t<key>StandardOutPath</key>\n\t<string>%s</string>\n", esc(a.LogFile))
	w("\t<key>StandardErrorPath</key>\n\t<string>%s</string>\n", esc(a.LogFile))
	w("</dict>\n</plist>\n")
	return b.Bytes()
}

// writePlist writes body to path through a temp file and a rename, with mode 0600.
func writePlist(path string, body []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(body)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr, os.Chmod(name, 0o600)); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}
