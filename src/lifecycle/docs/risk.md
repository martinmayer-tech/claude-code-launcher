# Risk: lifecycle

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | A stop between a reopen and its record opens a session twice | `Resume` refuses with `ErrSessionOpen` while the session runs, and the job records `reopened`. A fault test stops the job at every write and call. |
| R-002 | Two jobs run together | The lock refuses a second job while its holder runs. |
| R-003 | A torn write loses the job file | Every write uses a temp file, an `fsync`, and a rename. |
| R-004 | A reused pid keeps a stale lock | The error names the pid and the start time. |
| R-005 | A session cannot close | The job reports `close-failed`, leaves the session running, and exits 1. |
| R-006 | A hostile repo path or session id in the job file | The file has mode `0600` in a folder of mode `0700`. `resume` checks the id pattern. |
| R-007 | A timeout leaves a brew child running | The runner starts brew in its own process group and stops the group. A test with a real grandchild pins it. |
| R-008 | Brew output with a Remote Control URL reaches `update.json` or the log | The job cuts output to 4 KiB and drops each line that holds `http`. A test pins it. |
| R-009 | The hub fails to reopen | The job keeps the hub as `reopen-failed`, exits 1, and `ccl restore` retries it. |
| R-010 | A hostile string reaches the plist | The id comes from `crypto/rand`, and the plist writer escapes every string. |
