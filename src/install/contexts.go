package install

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"

	"github.com/martinmayer-tech/claude-code-launcher/src/lifecycle"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const launchctl = "/bin/launchctl"

// TerminalWindowProbe runs the probe command in a Terminal window.
type TerminalWindowProbe struct {
	Env
	Term terminal.Terminal
}

// Name returns the doctor check name.
func (*TerminalWindowProbe) Name() string { return "automation-terminal-window" }

// Probe opens a window that runs the probe command, waits, and closes the window.
func (p *TerminalWindowProbe) Probe(ctx context.Context) ProbeResult {
	out := p.resultPath()
	defer func() { _ = os.Remove(out) }()
	w, err := p.Term.Open(ctx, terminal.OpenRequest{
		Name: "ccl-probe", Dir: ProbeDir(p.DataDir), Command: p.Exe, Args: []string{"probe", "terminal", "--out", out},
	})
	if err != nil {
		return ProbeResult{Status: StatusFail, Detail: clip("could not open a Terminal window: " + err.Error()), Fix: fixFor(err)}
	}
	defer func() { _ = p.Term.Close(context.WithoutCancel(ctx), w) }()
	if r, ok := p.wait(out); ok {
		return r
	}
	return timedOut("a Terminal window", promptFix)
}

// LaunchdProbe runs the probe command in a one-off launchd job.
type LaunchdProbe struct {
	Env
	Runner lifecycle.Runner
	UID    int
	// Home and Path become the HOME and PATH of the job.
	Home, Path string
}

// Name returns the doctor check name.
func (*LaunchdProbe) Name() string { return "automation-launchd" }

// Probe loads a RunAtLoad job, waits for the result file, then unloads the job.
func (p *LaunchdProbe) Probe(ctx context.Context) ProbeResult {
	id := p.newID()
	out := filepath.Join(ProbeDir(p.DataDir), id+".json")
	plist := filepath.Join(ProbeDir(p.DataDir), id+".plist")
	label := "com.ccl.probe." + id
	defer func() { _ = os.Remove(out) }()
	if err := os.MkdirAll(ProbeDir(p.DataDir), 0o700); err != nil {
		return ProbeResult{Status: StatusFail, Detail: clip(err.Error()), Fix: "Check the permissions of the ccl data folder"}
	}
	if err := os.WriteFile(plist, probePlist(label, p.Exe, out, p.Home, p.Path), 0o600); err != nil {
		return ProbeResult{Status: StatusFail, Detail: clip(err.Error()), Fix: "Check the permissions of the ccl data folder"}
	}
	defer func() { _ = os.Remove(plist) }()
	domain := fmt.Sprintf("gui/%d", p.UID)
	if output, err := p.Runner.Run(ctx, lifecycle.Cmd{Path: launchctl, Args: []string{"bootstrap", domain, plist}}); err != nil {
		return ProbeResult{Status: StatusFail, Detail: clip("launchctl bootstrap failed: " + output), Fix: "Log in to the Mac desktop, then run ccl doctor again"}
	}
	defer func() {
		_, _ = p.Runner.Run(context.WithoutCancel(ctx), lifecycle.Cmd{Path: launchctl, Args: []string{"bootout", domain + "/" + label}})
	}()
	if r, ok := p.wait(out); ok {
		return r
	}
	return timedOut("a launchd job", promptFix)
}

func probePlist(label, exe, out, home, path string) []byte {
	var b bytes.Buffer
	esc := func(s string) string {
		var e bytes.Buffer
		_ = xml.EscapeText(&e, []byte(s))
		return e.String()
	}
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	w("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	w("<plist version=\"1.0\">\n<dict>\n")
	w("\t<key>Label</key>\n\t<string>%s</string>\n", esc(label))
	w("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, a := range []string{exe, "probe", "terminal", "--out", out} {
		w("\t\t<string>%s</string>\n", esc(a))
	}
	w("\t</array>\n")
	w("\t<key>EnvironmentVariables</key>\n\t<dict>\n")
	w("\t\t<key>PATH</key>\n\t\t<string>%s</string>\n", esc(path))
	w("\t\t<key>HOME</key>\n\t\t<string>%s</string>\n", esc(home))
	w("\t</dict>\n")
	w("\t<key>RunAtLoad</key>\n\t<true/>\n")
	w("</dict>\n</plist>\n")
	return b.Bytes()
}
