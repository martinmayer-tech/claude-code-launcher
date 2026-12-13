package cli

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/martinmayer-tech/claude-code-launcher/src/tui"
)

const (
	// gitTimeout limits the git read of one folder.
	gitTimeout = 2 * time.Second
	// shortHashLen is the length of the hash that names a detached head.
	shortHashLen = 7
)

// gitRun runs git and returns its standard output. It is a variable so tests
// can replace it.
var gitRun = func(ctx context.Context, args []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = gitEnv(os.Environ())
	// A child of git can hold the output open after the timeout stops git.
	cmd.WaitDelay = 100 * time.Millisecond
	return cmd.Output()
}

// gitEnv drops the variables that would make git ignore the folder after -C.
func gitEnv(env []string) []string {
	return slices.DeleteFunc(env, func(kv string) bool {
		key, _, _ := strings.Cut(kv, "=")
		return key == "GIT_DIR" || key == "GIT_WORK_TREE" || key == "GIT_INDEX_FILE"
	})
}

// parseGitStatus reads porcelain version 2 output. It reports false for output
// that names no branch.
func parseGitStatus(out []byte) (tui.GitState, bool) {
	var state tui.GitState
	var oid string
	for line := range strings.Lines(string(out)) {
		line = strings.TrimRight(line, "\n")
		if v, ok := strings.CutPrefix(line, "# branch.oid "); ok {
			oid = v
		} else if v, ok := strings.CutPrefix(line, "# branch.head "); ok {
			state.Branch = v
		} else if line != "" && !strings.HasPrefix(line, "#") {
			state.Dirty = true
		}
	}
	if state.Branch == "(detached)" {
		state.Branch = oid[:min(len(oid), shortHashLen)]
	}
	if state.Branch == "" {
		return tui.GitState{}, false
	}
	return state, true
}

// readGitState reads one folder. It takes no index lock and starts no file
// system monitor.
func readGitState(path string) (tui.GitState, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	out, err := gitRun(ctx, []string{
		"--no-optional-locks", "-c", "core.fsmonitor=false", "-C", path,
		"status", "--porcelain=v2", "--branch", "--untracked-files=no",
	})
	if err != nil {
		return tui.GitState{}, false
	}
	return parseGitStatus(out)
}

// GitStates reads the folders at the same time. It returns one entry for each
// folder with a branch.
func (tuiBackend) GitStates(paths []string) map[string]tui.GitState {
	var mu sync.Mutex
	var wg sync.WaitGroup
	states := make(map[string]tui.GitState, len(paths))
	for _, path := range paths {
		wg.Go(func() {
			if state, ok := readGitState(path); ok {
				mu.Lock()
				defer mu.Unlock()
				states[path] = state
			}
		})
	}
	wg.Wait()
	return states
}
