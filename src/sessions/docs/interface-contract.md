# Interface contract: sessions

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/sessions`. The command lives in `src/cli/open.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl open {repo}` | Opens a session named after the repo folder. Prints the name, session id, and window id, and says that the session awaits folder trust. |
| `ccl open {repo} --name {name}` | Uses the name. |
| `ccl open {repo} --json` | Prints `{"name","sessionId","windowId","awaitsTrust"}`. |

`{repo}` is a short name or a folder path. An argument with a `/`, or one that starts with `~` or `.`, is a path. Any other argument resolves through `repos.Resolve`.

| Exit code | Cause |
|-----------|-------|
| 0 | The session opened. |
| 1 | The folder is missing or holds no `.git`, the name is unknown or ambiguous, an explicit name is in use, or a system call failed. |
| 2 | A missing argument, an unknown flag, or a name outside the rule. |

## Go API

| Name | Use |
|------|-----|
| `Opener{Terminal, Registry, NewID}` | The open logic. `NewID` defaults to `terminal.NewUUID`. |
| `Open(ctx, Request{Repo, Name})` | Checks, opens, and records. Returns a `Result`. |

## Launch rule

| Argument to `claude` | Value |
|----------------------|-------|
| `--session-id` | A new UUID |
| `--name` | The session name |
| `--remote-control` | The session name |

## Names

With no `--name`, the name is the base name of the repo folder. If a registry entry holds it, the name takes `-2`, then `-3`. An explicit name that an entry holds fails.

## Errors

`ErrNotGitRepo`, `ErrInvalidName`, and `ErrNameInUse`. Test them with `errors.Is`. Errors from the terminal and registry components pass through unchanged.
