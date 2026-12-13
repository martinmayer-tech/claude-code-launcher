# Interface contract: lifecycle

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/lifecycle`. The commands live in `src/cli/snapshot.go`, `src/cli/restore.go`, and `src/cli/update.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl snapshot` | Records the live sessions, which are the `running` and `waiting` ones, closes them, and prints each state. Exit 1 if any close failed. |
| `ccl snapshot --json` | Prints `{"phase","idle","sessions":[{"name","state","detail"}]}`. |
| `ccl restore` | Closes any session still pending, reopens each closed session once in list order, and prints each state. With no job open, reopens the sessions that a restart ended, one line each. With none of those either, prints `No job is waiting.` and exits 0. Exits 1 if a session does not reopen. |
| `ccl restore --json` | Prints the same shape as `ccl snapshot --json`. |
| `ccl update` | Starts the update job in launchd, prints the job id and the status file path, and returns. |
| `ccl restart` | Starts the same job with no upgrade. |
| `ccl update --json`, `ccl restart --json` | Print `{"id","kind"}`. |
| `ccl job-run {update or restart} {id}` | Hidden. The plist calls it. It runs the job, writes `update.json`, and runs `launchctl bootout`. |

| Exit code | Cause |
|-----------|-------|
| 0 | The command finished, or no job was waiting. |
| 1 | A close failed in `ccl snapshot`, the job stayed open, a job is open, another job holds the lock, `launchctl` failed, or a system call failed. |
| 2 | An argument to `snapshot`, `restore`, `update`, or `restart`, or a bad argument to `job-run`. |

## Go API

| Name | Use |
|------|-----|
| `Job{Dir, Registry, Closer, Reopener, Alive, PID, Now, RepoExists}` | The job. The first four fields are required. The others default to a signal 0 probe, `os.Getpid`, `time.Now`, and `os.Stat`. |
| `Snapshot(ctx) (Report, error)` | Records, writes `snapshotted`, and closes. Refuses with `ErrJobOpen` while a job is open. |
| `Restore(ctx) (Report, error)` | Finishes the open job. Returns an idle report when none is open. |
| `Run(ctx) (Report, error)` | Takes a snapshot, then restores, under one lock. |
| `Exclusive(fn func() error) error` | Runs `fn` under the job lock. Returns `ErrLocked` while a live process holds it. |
| `Report{Phase, Sessions, Idle}` | The result. `Count(state)` counts the sessions in a state. |
| `Launcher{Dir, Exe, UID, Home, Path, Runner, Rand, Now}` | Writes the plist and runs `launchctl bootstrap`. |
| `Launcher.Start(ctx, kind) (string, error)` | Returns the job id. Refuses with `ErrJobOpen` while a job is open. |
| `Bootout(ctx, runner, uid, id)` | Runs `launchctl bootout` and ignores a failure. |
| `Updater{Job, Runner, Timeout, BrewPath, ClaudePath, Exists, LookPath, Now, Log}` | Runs the snapshot, the upgrade, and the restore. |
| `Updater.Run(ctx, kind, id) (Status, error)` | Writes `update.json` before the first step and after the last. Returns `ErrSessionsOpen` when a session stays closed. |
| `ReadStatus(dir) (Status, bool, error)` | Reads `update.json`. |
| `StatusPath(dir) string` | Returns the path of `update.json` in `dir`. |
| `TakeLock(dir) (release, error)` | Takes `job.lock` for the current process. Returns `ErrLocked` while a live process holds it. Takes over a stale lock. |
| `JobOpen(dir) (bool, error)` | Reports true when `job.json` holds a phase other than `done`. A missing file reports false. |
| `Runner`, `Cmd`, `ExecRunner` | The process call. `Cmd` holds `Path`, `Args`, `Env`, and `Dir`, the working folder. `ExecRunner` runs a process in its own group and stops the group when the context ends. |
| `ValidID(s) bool` | Checks for 16 lowercase hex digits. |

`Closer` fits `*sessions.Closer`. `Reopener` fits `*resume.Resumer`. The `cli` component adds the project Remote Control setting to each reopen. `Registry` fits `*registry.Registry`.

## Phases and states

| Phase | Meaning |
|-------|---------|
| `snapshotted` | The job recorded the sessions and is closing them. |
| `closed` | Every session left `pending`. |
| `reopening` | The job is reopening sessions. |
| `done` | No session sits in `pending`, `closed`, or `reopen-failed`. |

| State | Meaning |
|-------|---------|
| `pending` | Recorded and not closed. |
| `closed` | Closed and waiting to reopen. |
| `close-failed` | The close failed. The session keeps running and the job never reopens it. |
| `reopened` | Running again. |
| `reopen-failed` | The reopen failed. The next restore retries it. |
| `skipped` | The repo folder is missing. |

## Outcomes

| Outcome | Meaning |
|---------|---------|
| `upgraded` | `brew upgrade` exited 0 and the version changed. |
| `unchanged` | `brew upgrade` exited 0 and the version stayed the same. |
| `failed` | `brew upgrade` exited non-zero, or the job could not start. |
| `timeout` | `brew upgrade` ran past the limit. The runner stopped its process group. |
| `not-installed` | Neither `claude-code@latest` nor `claude-code` shows in `brew list --cask`, or brew is missing. |
| `restarted` | A restart job ran with no upgrade. |

## Errors

`ErrJobOpen`, `ErrLocked`, `ErrSchemaVersion`, and `ErrSessionsOpen`. Test them with `errors.Is`. Errors from `sessions`, `resume`, and `registry` pass through unchanged.
