# Interface contract: lifecycle

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/lifecycle`. The commands live in `src/cli/snapshot.go` and `src/cli/restore.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl snapshot` | Records the running sessions except the hub, closes them, and prints each state. Exit 1 if any close failed. |
| `ccl snapshot --json` | Prints `{"phase","idle","sessions":[{"name","state","detail"}]}`. |
| `ccl restore` | Closes any session still pending, reopens each closed session once, and prints each state. Prints `No job is waiting.` and exits 0 when no job is open. |
| `ccl restore --json` | Prints the same shape as `ccl snapshot --json`. |

| Exit code | Cause |
|-----------|-------|
| 0 | The command finished, or no job was waiting. |
| 1 | A close failed in `ccl snapshot`, the job stayed open in `ccl restore`, a job is open, another job holds the lock, or a system call failed. |
| 2 | An argument to either command. |

## Go API

| Name | Use |
|------|-----|
| `Job{Dir, Registry, Closer, Reopener, Alive, PID, Now, RepoExists}` | The job. The first four fields are required. The others default to a signal 0 probe, `os.Getpid`, `time.Now`, and `os.Stat`. |
| `Snapshot(ctx) (Report, error)` | Records, writes `snapshotted`, and closes. Refuses with `ErrJobOpen` while a job is open. |
| `Restore(ctx) (Report, error)` | Finishes the open job. Returns an idle report when none is open. |
| `Run(ctx) (Report, error)` | Takes a snapshot, then restores, under one lock. Step 9 calls it. |
| `Report{Phase, Sessions, Idle}` | The result. `Count(state)` counts the sessions in a state. |

`Closer` fits `*sessions.Closer`. `Reopener` fits `*resume.Resumer`. `Registry` fits `*registry.Registry`.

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

## Errors

`ErrJobOpen`, `ErrLocked`, and `ErrSchemaVersion`. Test them with `errors.Is`. Errors from `sessions`, `resume`, and `registry` pass through unchanged.
