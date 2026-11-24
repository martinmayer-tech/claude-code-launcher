# Interface contract: hub

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/hub`. The command lives in `src/cli/hub.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl hub start` | Starts or resumes the hub. Prints the session id and window id, and the update status when the file exists. |
| `ccl hub start --json` | Prints `{"name","sessionId","windowId","resumed","alreadyRunning","updateStatus"}`. |
| `ccl hub ensure` | Checks the hub once. Reopens it when gone, within the backoff limit. Prints what it did. |
| `ccl hub ensure --json` | Prints `{"action","reason","sessionId","windowId"}`. The action is `running`, `started`, or `skipped`. |
| `ccl hub agent install` | Writes the launch agent plist and loads it. Prints the plist path. |
| `ccl hub agent remove` | Unloads the agent and deletes the plist. |
| `ccl hub agent install --json`, `ccl hub agent remove --json` | Print `{"plist","done"}`. The `done` field reads `installed` or `removed`. |

| Exit code | Cause |
|-----------|-------|
| 0 | The hub started, resumed, or already ran. |
| 1 | A session named `hub` lacks the hub flag, the hub folder is not writable, the status file is unreadable, `ccl hub ensure` found the hub unhealthy, `launchctl bootstrap` failed, or a system call failed. |
| 2 | Any argument other than `start`, `ensure`, `agent install`, or `agent remove`. |

`ccl hub ensure` exits 0 when it skips because a job holds the lock or stays open.

## Go API

| Name | Use |
|------|-----|
| `Starter{Terminal, Registry, Procs, Dir, StatusFile, NewID}` | The start logic. `NewID` defaults to `terminal.NewUUID`. |
| `Start(ctx)` | Writes the folder, opens or reports the hub, and records it. Returns a `Result`. |
| `Install(dir)` | Writes the three hub files into `dir`. |
| `Starter.Running()` | Reports whether an entry has the hub flag, a tty, and a `claude` process on that tty. |
| `Processes` | One method, `OnTTY(tty)`. `resume.NewProcesses` satisfies it. |
| `Supervisor{Hub, Dir, Lock, JobOpen, Now}` | The supervisor. `Hub` fits `*Starter`. `Dir` holds `hub-health.json`. `Now` defaults to `time.Now`. |
| `Supervisor.Ensure(ctx)` | Takes the lock, skips an open job, checks the hub, and starts it within the backoff limit. Returns an `EnsureResult`. |
| `EnsureResult{Action, Reason, SessionID, WindowID, TTY}` | The result. The actions are `ActionRunning`, `ActionStarted`, `ActionSkipped`, and `ActionUnhealthy`. |
| `Agent{Dir, Exe, LogFile, UID, Home, Path, Runner}` | The launch agent. All paths must be absolute. |
| `Agent.Install(ctx)`, `Agent.Remove(ctx)`, `Agent.PlistPath()` | Write and load the plist, unload and delete it, and name it. |
| `Health` | The shape of `hub-health.json`. |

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

`ErrNameInUse` and `ErrUnhealthy`. Test each with `errors.Is`. Errors from the terminal and registry components pass through unchanged.
