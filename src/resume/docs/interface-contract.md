# Interface contract: resume

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/resume`. The command lives in `src/cli/resume.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl resume {repo}` | Prints one line for each past session: id, last activity, title. Newest first. Exit 0. |
| `ccl resume {repo} --json` | Prints `{"repo","sessions":[{"id","title","cwd","lastActive"}]}`. |
| `ccl resume {repo} {id}` | Reopens the session in a new window. Prints the id, name, and window id. |
| `ccl resume {repo} {id} --name {name}` | Names the window and the registry entry. The default is the base name of the repo folder. |

`{repo}` is a project name that `ccl project list` shows. The `cli` component resolves it before `resume` runs. `{id}` is a full session id or a unique prefix.

| Exit code | Cause |
|-----------|-------|
| 0 | Success, or an empty list |
| 1 | The session is open, the name is in use, the resume failed, or a system call failed |
| 2 | A missing repo folder, an invalid repo name, an unknown flag, a bad id, no such session, or an ambiguous prefix |

## Go API

| Name | Use |
|------|-----|
| `ReadTranscript(path)` | Returns a `Transcript` with the id, folder, entrypoint, title, and time. |
| `ListSessions(root, repo)` | Returns the sessions of the repo, newest first. A missing root gives an empty list. |
| `DefaultRoot()` | Returns `~/.claude/projects`, or `$CLAUDE_CONFIG_DIR/projects`. |
| `FindSession(sessions, idOrPrefix)` | Returns one session. Fails with `ErrInvalidID`, `ErrNoSession`, or `ErrAmbiguous`. |
| `Resumer{Terminal, Registry, Procs, Sleep}` | The resume logic. `Sleep` defaults to `time.Sleep`. |
| `Resume(ctx, Request)` | Opens the window and watches it for 10 seconds. Returns a `Result`. |
| `NewProcesses()` | Returns a `Processes` that runs `ps`. |

## Launch rules

- The registry tty check skips an `exited` entry, because a reboot reuses tty names. The process list still finds a running session by its id.
- A successful resume clears `endedAtRestart` on every entry that holds the session id.

| Attempt | Arguments to `claude` |
|---------|----------------------|
| First, Remote Control off | `--resume {id} --name {n}` |
| First, Remote Control on | `--resume {id} --name {n} --remote-control {n}` |
| Second, only with Remote Control on and after an early exit | The first set plus `--settings {"remoteControlAtStartup":true}` |

`Request.RemoteControl` defaults to false. With it off, the second attempt repeats the first and `Result.Fallback` stays false.

## Errors

`ErrInvalidID`, `ErrNoSession`, `ErrAmbiguous`, `ErrSessionOpen`, `ErrNameInUse`, and `ErrResumeFailed`. Test them with `errors.Is`. Errors from the terminal and registry components pass through unchanged.
