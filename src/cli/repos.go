package cli

import (
	"errors"
	"os"
	"strings"

	"github.com/martinmayer-tech/claude-code-launcher/src/repos"
)

// reposHome and reposEnv are variables so tests can replace them.
var (
	reposHome = os.UserHomeDir
	reposEnv  = os.Getenv
)

func init() {
	Register(Command{
		Name:    "repos",
		Summary: "List local git repos, or resolve one name",
		Run:     runRepos,
	})
}

func runRepos(ctx *Context, args []string) error {
	if len(args) > 1 {
		return UsageErrorf("usage: ccl repos [--json] [name]")
	}
	roots, list, err := catalogue()
	if err != nil {
		return err
	}
	if len(args) == 1 {
		return printResolvedRepo(ctx, list, args[0])
	}
	if list == nil {
		list = []repos.Repo{}
	}
	lines := make([]string, len(list))
	for i, r := range list {
		lines[i] = r.Name + "  " + r.Path
	}
	text := strings.Join(lines, "\n")
	if text == "" {
		text = "no repos found under " + strings.Join(roots, ", ")
	}
	return ctx.Print(text, map[string]any{"roots": roots, "repos": list})
}

func printResolvedRepo(ctx *Context, list []repos.Repo, name string) error {
	r, err := repos.Resolve(list, name)
	if errors.Is(err, repos.ErrInvalidName) {
		return UsageErrorf("%s", err.Error())
	}
	if err != nil {
		return err
	}
	return ctx.Print(r.Name+"  "+r.Path, map[string]any{"repo": r})
}

// catalogue loads the repo config and lists the repos under its roots.
func catalogue() ([]string, []repos.Repo, error) {
	home, err := reposHome()
	if err != nil {
		return nil, nil, err
	}
	cfg, err := repos.Load(repos.ConfigPath(home))
	if err != nil {
		return nil, nil, err
	}
	return repos.List(cfg, reposEnv, home)
}
