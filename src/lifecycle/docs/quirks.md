# Quirks: lifecycle

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- A reused pid keeps a stale lock until that pid ends. The error names the pid and the start time, and the user deletes `job.lock`.
- A stop between a successful reopen and its write leaves the state `closed`. The next run calls `Resume`, which refuses with `ErrSessionOpen`, and the job records `reopened`. The rule depends on that refusal.
- The snapshot trusts the reconciled status. A session that reads `window-lost` or `unknown` stays out of the job.
- A close failure ends a session's part in the job. The session keeps running, and no restore retries the close.
- No agent has run a real `ccl snapshot` or `ccl restore`. The human records that run.
