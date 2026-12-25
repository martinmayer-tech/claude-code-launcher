# Interface contract: registry

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/registry`. It ships no `ccl` command.

## Go API

| Name | Use |
|------|-----|
| `Open(dir, opts...)` | Returns a handle. It touches no file until a call needs one. |
| `DefaultDir()` | Returns `~/Library/Application Support/ccl`. |
| `List()` | Returns every entry sorted by name. A missing file gives an empty list. |
| `Add(Entry)` | Adds an entry. Fails with `ErrInvalidName` or `ErrExists`. Sets both timestamps and defaults the status to `unknown`. |
| `Update(name, fn)` | Applies `fn` to the entry. Name and `createdAt` stay fixed. Fails with `ErrNotFound`. |
| `Remove(name)` | Deletes the entry. Fails with `ErrNotFound`. |
| `RemoveByRepoPath(path)` | Deletes every entry whose repo path equals `path` and returns the count. A path with no entry deletes nothing and gives no error. |
| `External()` | Returns the live Claude Code sessions that no live entry holds and that run on the tty of no live entry, in pid order, as `External{PID, SessionID, CWD, Status, StatusUpdatedAt}`. It writes nothing. A missing session folder gives an empty result. |
| `Reconcile()` | Sets each status from live windows and processes, stores it, and returns the entries. Fails with `ErrNoWindowLister` if no lister is set. |

## Options

| Option | Use |
|--------|-----|
| `WithClock(func() time.Time)` | Sets the clock. The default is `time.Now`. |
| `WithWindowLister(WindowLister)` | Sets the source of live windows. Required for `Reconcile`. |
| `WithProcessLister(ProcessLister)` | Sets the source of process command lines. The default runs `ps -t {tty} -o command=`. |
| `WithSessionStates(SessionStateReader)` | Sets the source of Claude Code session states. The default reads `~/.claude/sessions`. Nil turns the `waiting` status off. |

| `WithPIDProber(PIDProber)` | Sets the source of the tty and command line of one pid. The default runs `ps -o tty=,command= -p {pid}`. Nil turns the match by process off. |
| `WithExternalSource(ExternalSource)` | Sets the source of live Claude Code sessions. The default reads `~/.claude/sessions`. Nil turns `External` off. |
| `WithBootTime(BootTimeSource)` | Sets the source of the last boot time. The default runs `sysctl -n kern.boottime`. |
| `ClaudeExternals(dir, alive)`, `DefaultExternals()` | Build a source over a session folder. A nil `alive` checks the pid with signal 0. |

## Interfaces

| Interface | Method |
|-----------|--------|
| `WindowLister` | `Windows() ([]Window, error)` with `Window{ID, Title, TTY}` |
| `ProcessLister` | `Commands(tty string) ([]string, error)` |
| `PIDProber` | `Probe(pid int) (tty, command string, err error)` |
| `ExternalSource` | `Externals() ([]External, error)` lists the live session files that decode |
| `SessionStateReader` | `States() (map[string]string, error)` maps a session id to the Claude Code status |
| `BootTimeSource` | `BootTime() (time.Time, error)` |

## Reconcile rules

`Reconcile` sets `endedAtRestart` when an entry moves from `running`, `waiting`, or `window-lost` to `exited`. The old `updatedAt` of the entry must also be before the boot time. It reads the boot time only for such a move. A failed read marks nothing. `Reconcile` and `Update` clear the flag when an entry turns live.

| Window found | Process with `claude` on the tty | Status |
|--------------|----------------------------------|--------|
| yes | yes | `running` |
| no | yes | `window-lost` |
| yes or no | no | `exited` |
| any | lister error, or no tty known | `unknown` |
| yes | yes, and the Claude Code file for the entry's session id reports `waiting` | `waiting` |

`Status.Live()` is true for `running` and `waiting`. A caller that means "alive" uses it.

A process counts for an entry with a session id only when its command line runs `claude` with that id. The forms are `--session-id {id}`, `--session-id={id}`, `--resume {id}`, `--resume={id}`, and `-r {id}`. The id must match a whole token. If the tty holds `claude` with another id, the entry reads `exited`. An entry with no session id counts any command line that contains `claude`.

A live entry follows a session file by process. Suppose a session file's pid runs claude on the entry's tty. The entry then stores that file's session id and stays live. Its command line may still name the old id. An exited entry never takes an id.

An exited entry returns to live when the session file on its tty names its own id. One id gives at most one returned entry. A live entry keeps the id. Otherwise the entry with the latest `updatedAt` returns.

A window matches an entry by tty, then by window id, then by a title that contains the entry name.

## Errors

`ErrSchemaVersion`, `ErrExists`, `ErrNotFound`, `ErrInvalidName`, and `ErrNoWindowLister`. Test them with `errors.Is`.
