# Purpose: lifecycle

The `lifecycle` component runs the job that closes every session and reopens it later. It owns `job.json`, `job.lock`, and `update.json`. A job that stops at any point finishes on the next run and opens no session twice. It also runs the update and the restart as a one-shot launchd job.

## Responsibilities

- Record the running sessions, then close each one. A snapshot leaves the hub out unless the caller asks for it.
- Reopen each closed session by resume, exactly once, and reopen the hub after every other session.
- Write each phase and each session state through a temp file before the next action.
- Hold a lock with the pid and the start time, and take over a stale lock.
- Skip and report a session whose repo folder is missing.
- Write a plist, run `launchctl bootstrap`, and return a job id for `ccl update` and `ccl restart`.
- Export `TakeLock` and `JobOpen`, so the hub supervisor takes the same lock and reads the job phase.
- Find the Claude Code cask, upgrade it with a 10-minute timeout, and write `update.json`.

## Not responsible for

- Closing or reopening a window. The `sessions` and `resume` components do that.
- Writing `sessions.json`. The `registry` component owns it.
- The hub session and its supervisor.
- A command that prints `update.json`.
- Any third-party Go module.

## Layout

| Path | Holds |
|------|-------|
| `src/lifecycle/state.go` | The job types, and the atomic read and write of `job.json` |
| `src/lifecycle/lock.go` | The lock with a pid and a start time |
| `src/lifecycle/job.go` | `Snapshot`, `Restore`, and `Run`, with the hub-last reopen |
| `src/lifecycle/status.go` | The status file `update.json` and the output scrub |
| `src/lifecycle/brew.go` | The process runner and the cask lookup |
| `src/lifecycle/launchd.go` | The plist and the launcher |
| `src/lifecycle/update.go` | The updater that runs the whole job |
