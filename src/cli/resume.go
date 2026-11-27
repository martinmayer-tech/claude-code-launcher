package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/registry"
	"github.com/martinmayer-tech/claude-code-launcher/src/resume"
	"github.com/martinmayer-tech/claude-code-launcher/src/terminal"
)

const resumeUsage = "usage: ccl resume {repo} [{id}] [--name {name}]"

// resumeRoot and newResumer are variables so tests can swap them.
var (
	resumeRoot = resume.DefaultRoot
	newResumer = defaultResumer
	// resolveRepo turns the repo argument into a folder.
	resolveRepo = resumeRepoFolder
)

func init() {
	Register(Command{
		Name:    "resume",
		Summary: "List past sessions of a repo, or resume one",
		Run:     runResume,
	})
}

// defaultResumer wires the real terminal, registry, and process list.
func defaultResumer() (*resume.Resumer, error) {
	dir, err := registry.DefaultDir()
	if err != nil {
		return nil, err
	}
	return &resume.Resumer{
		Terminal: &terminal.AppleScript{Dir: filepath.Join(dir, "launchers")},
		Registry: registry.Open(dir),
		Procs:    resume.NewProcesses(),
	}, nil
}

// resumeRepoFolder resolves a short repo name, or a folder path, to the folder.
// A transcript holds the real path, so the result follows symbolic links.
func resumeRepoFolder(arg string) (string, error) {
	folder, err := openRepoFolder(arg)
	if err != nil {
		return "", err
	}
	return repoFromPath(folder)
}

// repoFromPath expands ~, makes the path absolute, and follows symbolic links.
func repoFromPath(arg string) (string, error) {
	if arg == "~" || strings.HasPrefix(arg, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		arg = filepath.Join(home, strings.TrimPrefix(arg, "~"))
	}
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", UsageErrorf("repo folder %q does not exist", arg)
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", UsageErrorf("repo %q is not a folder", arg)
	}
	return resolved, nil
}

// parseResumeArgs splits the arguments into positionals and the --name value.
func parseResumeArgs(args []string) (pos []string, name string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--name":
			if i+1 >= len(args) {
				return nil, "", UsageErrorf("--name needs a value. %s", resumeUsage)
			}
			i++
			name = args[i]
		case strings.HasPrefix(a, "--name="):
			name = strings.TrimPrefix(a, "--name=")
		case strings.HasPrefix(a, "-"):
			return nil, "", UsageErrorf("unknown flag %q. %s", a, resumeUsage)
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 || len(pos) > 2 {
		return nil, "", UsageErrorf("%s", resumeUsage)
	}
	return pos, name, nil
}

func runResume(ctx *Context, args []string) error {
	pos, name, err := parseResumeArgs(args)
	if err != nil {
		return err
	}
	repo, err := resolveRepo(pos[0])
	if err != nil {
		return err
	}
	sessions, err := resume.ListSessions(resumeRoot(), repo)
	if err != nil {
		return err
	}
	if len(pos) == 1 {
		return printSessions(ctx, repo, sessions)
	}
	found, err := resume.FindSession(sessions, pos[1])
	if err != nil {
		if errors.Is(err, resume.ErrInvalidID) || errors.Is(err, resume.ErrNoSession) || errors.Is(err, resume.ErrAmbiguous) {
			return UsageErrorf("%s. Run ccl resume %s to list the sessions", err, pos[0])
		}
		return err
	}
	r, err := newResumer()
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(ctx.Stderr, "Opening the session. Waiting 10 seconds to confirm that it stays up.")
	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	res, err := r.Resume(runCtx, resume.Request{Repo: repo, Session: found, Name: name, RemoteControl: remoteControlFor(repo)})
	if err != nil {
		return err
	}
	text := fmt.Sprintf("Resumed session %s as %s in window %s", res.SessionID, res.Name, res.Window.ID)
	if res.Fallback {
		text += " (started with --settings)"
	}
	return ctx.Print(text, map[string]any{
		"name":      res.Name,
		"sessionId": res.SessionID,
		"windowId":  res.Window.ID,
		"fallback":  res.Fallback,
	})
}

func printSessions(ctx *Context, repo string, sessions []resume.Session) error {
	if sessions == nil {
		sessions = []resume.Session{}
	}
	var text string
	if len(sessions) == 0 {
		text = "No past sessions found for " + repo
	}
	lines := make([]string, 0, len(sessions))
	for _, s := range sessions {
		title := s.Title
		if title == "" {
			title = "(no title)"
		}
		lines = append(lines, fmt.Sprintf("%-36s  %s  %s", s.ID, s.LastActive.Local().Format("2006-01-02 15:04"), title))
	}
	if len(lines) > 0 {
		text = strings.Join(lines, "\n")
	}
	return ctx.Print(text, map[string]any{"repo": repo, "sessions": sessions})
}
