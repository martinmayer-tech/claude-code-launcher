# Interface contract: hub

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/hub`. The command lives in `src/cli/hub.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl hub start` | Starts or resumes the hub. Prints the session id and window id, and the update status when the file exists. |
| `ccl hub start --json` | Prints `{"name","sessionId","windowId","resumed","alreadyRunning","updateStatus"}`. |

| Exit code | Cause |
|-----------|-------|
| 0 | The hub started, resumed, or already ran. |
| 1 | A session named `hub` lacks the hub flag, the hub folder is not writable, the status file is unreadable, or a system call failed. |
| 2 | Any argument other than the single word `start`. |

## Go API

| Name | Use |
|------|-----|
| `Starter{Terminal, Registry, Procs, Dir, StatusFile, NewID}` | The start logic. `NewID` defaults to `terminal.NewUUID`. |
| `Start(ctx)` | Writes the folder, opens or reports the hub, and records it. Returns a `Result`. |
| `Install(dir)` | Writes the three hub files into `dir`. |
| `Processes` | One method, `OnTTY(tty)`. `resume.NewProcesses` satisfies it. |

## Launch rule

| Case | Arguments to `claude` |
|------|----------------------|
| No hub entry | `--session-id {new uuid} --name hub --remote-control Launcher` |
| Hub entry, no `claude` on its tty | `--resume {session id} --name hub --remote-control Launcher` |
| Hub entry, `claude` on its tty | No window opens. |

## Hub folder

| Path | Holds |
|------|-------|
| `CLAUDE.md` | The trust rules. |
| `.claude/skills/ccl/SKILL.md` | The `ccl` skill. |
| `.claude/settings.json` | The allow, ask, and deny lists. |

The allow list holds `Bash(ccl list:*)`, `open`, `resume`, `close`, and `repos`. The ask list holds `update`, `restart`, and `close *--all*`. The deny list holds `install` and `uninstall`.

## Errors

`ErrNameInUse`. Test it with `errors.Is`. Errors from the terminal and registry components pass through unchanged.
