package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/projects"
	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

// These variables are the wait settings and the seams that tests replace.
var (
	// trustPollEvery is the time between two reads of the trust flag.
	trustPollEvery = 2 * time.Second
	// trustWaitFor is the longest wait for the trust flag.
	trustWaitFor = 2 * time.Minute

	newTrustTerminal           = defaultTrustTerminal
	trustInput       io.Reader = os.Stdin
	stdinIsTerminal            = func() bool { return isTerminal(os.Stdin) }
)

// defaultTrustTerminal wires the real Terminal. Its launchers share the folder
// that the sessions use.
func defaultTrustTerminal() (terminal.Terminal, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")}, nil
}

// addProjectOffering is addProject for the command line. When Claude Code does
// not trust the folder, it offers to open Claude Code there. It asks only on a
// terminal and never with --json.
func addProjectOffering(ctx *Context, arg, name string) (string, string, error) {
	home, name, folder, err := resolveAdd(arg, name)
	if err != nil {
		return "", "", err
	}
	trustErr := projects.CheckTrusted(projects.ClaudeJSONPath(home), folder)
	if trustErr != nil {
		if ctx.JSON || !stdoutIsTerminal(ctx.Stdout) || !stdinIsTerminal() || !askToOpen(ctx, folder) {
			return "", "", trustErr
		}
		if err := openAndWaitForTrust(home, folder); err != nil {
			return "", "", err
		}
	}
	return saveProject(name, folder)
}

// askToOpen asks whether to open Claude Code in the folder. Only y and yes,
// in any case, count as yes. End of input counts as no.
func askToOpen(ctx *Context, folder string) bool {
	_, _ = fmt.Fprintf(ctx.Stdout, "Open Claude Code in %s to accept the trust prompt? [y/N] ", folder)
	line, _ := bufio.NewReader(trustInput).ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}

// openAndWaitForTrust opens a Terminal window that runs claude in the folder,
// then waits for the trust flag. The window is not a registry entry, and ccl
// never writes the Claude Code state file.
func openAndWaitForTrust(home, folder string) error {
	term, err := newTrustTerminal()
	if err != nil {
		return err
	}
	_, err = term.Open(context.Background(), terminal.OpenRequest{
		Name:    "trust-" + filepath.Base(folder),
		Dir:     folder,
		Command: "claude",
	})
	if err != nil {
		return err
	}
	return waitForTrust(projects.ClaudeJSONPath(home), folder)
}

// waitForTrust reads the trust flag every trustPollEvery until it passes or
// trustWaitFor ends. On timeout it returns the last trust error, which names
// the folder.
func waitForTrust(claudeJSON, folder string) error {
	deadline := time.Now().Add(trustWaitFor)
	for {
		err := projects.CheckTrusted(claudeJSON, folder)
		if err == nil {
			return nil
		}
		left := time.Until(deadline)
		if left <= 0 {
			return err
		}
		time.Sleep(min(trustPollEvery, left))
	}
}
