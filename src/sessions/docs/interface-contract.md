# Interface contract: sessions

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/sessions`. The commands live in `src/cli/open.go`, `src/cli/list.go`, and `src/cli/close.go`.

## Go API additions

| Name | Use |
|------|-----|
| `PruneLaunchers(ctx, dir, lister, entries, now)` | List the live windows, keep the launcher of every window except one that belongs to an `exited` entry, and remove other launchers older than `LauncherGrace`. If the list fails, remove nothing and return the error. |
| `LauncherGrace` | One minute. A younger launcher stays. |
| `PruneExited(reg, entries, olderThan, now)` | Remove each entry that reads `exited` through `Registry.Remove`. With `olderThan` above 0, remove only an entry whose `updatedAt` is more than `olderThan` before `now`. Return the removed names. Never remove another status. An entry that is already gone counts as no removal. |
| `DropAge` | Seven days. `ccl list` and the first load of the TUI use it. |

## Command line

| Call | Result |
|------|--------|
| `ccl open {repo}` | Opens a session named after the repo folder. Prints the name, session id, and window id, and says that the session awaits folder trust. |
| `ccl open {repo} --name {name}` | Uses the name. |
| `ccl open {repo} --json` | Prints `{"name","sessionId","windowId","awaitsTrust"}`. |

| `ccl list` | Prints one row per entry with the name, reconciled status, Remote Control marker (`RC`), and repo. Prints `no sessions` for an empty registry. |
| `ccl list --json` | Prints `{"sessions":[{"name","repoPath","sessionId","windowId","status","remoteControl"}]}`. |
| `ccl list` | Also drops each exited entry older than `DropAge` before it prints. |
| `ccl list --prune` | Removes every exited entry and prints `pruned {name}` for each, then the list. With `--json`, the object adds `"pruned":[names]`. |
| `ccl close {name}` | Closes the session. Prints the name, the method, and the kept session id. |
| `ccl close {name} --json` | Prints `{"name","sessionId","method"}`. |
| `ccl close --all` | Closes every entry in name order except an entry that reads `exited`. Exit 1 if any close failed. |
| `ccl close --all --json` | Prints `{"results":[{"name","ok","skipped","method","error"}]}`. |

`{repo}` is a project name. The `cli` component resolves it through `projects` before the command runs.

| Exit code | Cause |
|-----------|-------|
| 0 | The session opened. |
| 1 | The folder is missing or holds no `.git`, the name is unknown or ambiguous, an explicit name is in use, or a system call failed. |
| 2 | A missing argument, an unknown flag, a name outside the rule, an argument to `ccl list` other than `--prune`, or `ccl close` with a name and `--all` or with neither. |

## Go API

| Name | Use |
|------|-----|
| `Opener{Terminal, Registry, NewID}` | The open logic. `NewID` defaults to `terminal.NewUUID`. |
| `Open(ctx, Request{Repo, Name, RemoteControl})` | Checks, opens, and records. Returns a `Result`. |
| `Closer{Terminal, Registry, Procs, Signal, Clock}` | The close logic. `Terminal` is a `Console` that holds `Terminal`, `Lister`, and `Sender`. The other fields default to `ps`, a real `SIGTERM`, and the system clock. |
| `Close(ctx, name) (CloseResult, error)` | Closes one session by registry name. `CloseResult` holds `Name`, `SessionID`, and `Method`. |
| `CloseAll(ctx) ([]AllResult, error)` | Closes every entry except exited entries. `AllResult` holds `Name`, `Skipped`, `Result`, and `Err`. |
| `AnyFailed(results)` | Reports whether any result holds an error. |
| `WindowSource(lister)` | Returns the `registry.WindowLister` that reads windows from a terminal `Lister`. |
| `NewProcesses()`, `OSSignaler{}` | The real `ps` reader and `SIGTERM` sender. |

## Launch rule

| Argument to `claude` | Value |
|----------------------|-------|
| `--session-id` | A new UUID |
| `--name` | The session name |
| `--remote-control` | The session name. Passed only when `Request.RemoteControl` is true. The default is off. |

## Names

With no `--name`, the name is the base name of the repo folder. If a registry entry holds it, the name takes `-2`, then `-3`. An explicit name that an entry holds fails.

## Close timeline

| Step | Rule |
|------|------|
| 1. Find the entry | A registry name only. An unknown name fails with `registry.ErrNotFound`. |
| 2. tty check | A `claude` process that names the session id passes. Other processes on the tty, such as MCP servers, do not count against it. If none names the session, any other non-shell process, or an entry with no tty, fails with `ErrWrongProcess`. A tty with only shells means the session ended. |
| 3. Window list | `Terminal.List` finds the window by tty. An entry that reads `exited` skips the tty match, because macOS reuses a tty name after a reboot. It matches a window by window id when the title names the session. A failure, such as a permission denial, stops the close before it acts. |
| 4. `/exit` | `Send` types `/exit` into the window. The close polls every 500 milliseconds for up to 15 seconds. With no window, this step is skipped. |
| 5. `SIGTERM` | Each pid that names the session gets `SIGTERM`. The close polls for up to 10 more seconds. A survivor fails with `ErrStillRunning`. The window stays open and the entry stays `running`. |
| 6. Finish | The window closes. The entry becomes `exited` and keeps its session id, repo path, and name. |

Tests inject the clock, so they wait for no real time.

## Errors

`ErrNotGitRepo`, `ErrInvalidName`, `ErrNameInUse`, `ErrWrongProcess`, and `ErrStillRunning`. Test them with `errors.Is`. Errors from the terminal and registry components pass through unchanged.
