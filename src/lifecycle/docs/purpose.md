# Purpose: lifecycle

The `lifecycle` component runs the job that closes every session and reopens it later. It owns `job.json` and `job.lock`. A job that stops at any point finishes on the next run and opens no session twice.

## Responsibilities

- Record the running sessions except the hub, then close each one.
- Reopen each closed session by resume, exactly once.
- Write each phase and each session state through a temp file before the next action.
- Hold a lock with the pid and the start time, and take over a stale lock.
- Skip and report a session whose repo folder is missing.

## Not responsible for

- Closing or reopening a window. The `sessions` and `resume` components do that.
- Writing `sessions.json`. The `registry` component owns it.
- The update and the restart as a launchd job. Step 9 owns them.
- The hub session.
- Any third-party Go module.

## Layout

| Path | Holds |
|------|-------|
| `src/lifecycle/state.go` | The job types, and the atomic read and write of `job.json` |
| `src/lifecycle/lock.go` | The lock with a pid and a start time |
| `src/lifecycle/job.go` | `Snapshot`, `Restore`, and `Run` |
