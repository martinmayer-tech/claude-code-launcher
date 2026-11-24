# Scope: lifecycle

## In scope

- The job file, the lock, and the phases `snapshotted`, `closed`, `reopening`, and `done`.
- `ccl snapshot` and `ccl restore`.
- A skip with a report for a missing repo folder.
- Fault-injection tests that stop the job at every write and call.

## Out of scope

- The update and the restart as a launchd job (step 9).
- The hub session and its restart (steps 10 and 11).
- A change to how `close` or `resume` work.
- A retry of a close that failed.

## Deferred

Nothing deferred.
