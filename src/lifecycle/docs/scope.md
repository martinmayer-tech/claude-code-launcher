# Scope: lifecycle

## In scope

- The job file, the lock, and the phases `snapshotted`, `closed`, `reopening`, and `done`.
- `ccl snapshot` and `ccl restore`.
- A skip with a report for a missing repo folder.
- Fault-injection tests that stop the job at every write and call.
- `ccl update`, `ccl restart`, and the hidden `ccl job-run`.
- The launchd plist, the launcher, and the `launchctl bootstrap` and `bootout` calls.
- The cask lookup, the upgrade with a 10-minute timeout, and the two `claude --version` reads.
- The status file `update.json`.
- The hub-last reopen and the `hub` field in `job.json`.
- `TakeLock` and `JobOpen`, for the hub supervisor.

## Out of scope

- The hub session and its supervisor. The `hub` component owns both.
- A command that prints `update.json`. The doctor in step 12 may read it.
- A retry of a failed upgrade.
- A change to how `close` or `resume` work.
- A retry of a close that failed.

## Deferred

Nothing deferred.
