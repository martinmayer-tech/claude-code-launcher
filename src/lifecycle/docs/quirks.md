# Quirks: lifecycle

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- A reused pid keeps a stale lock until that pid ends. The error names the pid and the start time, and the user deletes `job.lock`.
- A stop between a successful reopen and its write leaves the state `closed`. The next run calls `Resume`, which refuses with `ErrSessionOpen`, and the job records `reopened`. The rule depends on that refusal.
- The snapshot trusts the reconciled status. A session that reads `window-lost` or `unknown` stays out of the job.
- A close failure ends a session's part in the job. The session keeps running, and no restore retries the close.
- The update job closes the hub window, so no window shows its progress. `update.json` and `logs/{id}.log` carry it.
- The job ignores a failed `launchctl bootout`. A loaded label with no running process costs nothing and ends at logout.
- The process runner starts brew in its own process group and sends `SIGKILL` to the group on a timeout. A brew helper that leaves the group survives.
- `ccl restore` reopens the hub last for any job file, because `job.json` records the `hub` field. A step 8 file has no such field, so it reopens in list order.
- No agent has run a real `ccl snapshot`, `ccl restore`, `ccl update`, or `ccl restart`. CI has no GUI session, so the tests use a fake `launchctl`. The human records that run.
