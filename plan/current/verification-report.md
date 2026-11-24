# Verification report - 0000016-snapshot-restore

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it on macOS with `HOME` set to a temporary folder. It started no real Terminal window, because the Automation grant is human-verified. The success paths with sessions run against fakes for the registry, the close, and the resume.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `TestReq001FaultBeforeRenameKeepsOldFile` | verified | A fault between the temp write and the rename leaves the old file with the earlier phase and no temp file. |
| REQ-001 AC-2 | `TestReq001LiveLockRefuses`, and ran `ccl snapshot` with a lock that names a running pid | verified | Exit 1. The error names the pid and the start time, and the job changed nothing. |
| REQ-001 AC-3 | `TestReq001StaleLockGivesWay`, and ran `ccl snapshot` with a lock that names pid 999999 | verified | The job took the lock, ran, and released it. |
| REQ-001 schema | Ran `ccl snapshot` and `ccl restore` with a `job.json` of schema version 2 | verified | Exit 1 with `unsupported job schema version: 2`. The file stayed unchanged. |
| REQ-001 modes | `TestReq001SaveLoadRoundTripAndModes`, and listed the real folder | verified | The folder reads `drwx------` and `job.json` reads `-rw-------`. |
| REQ-002 AC-1 | `TestReq002SnapshotRecordsRunningNonHubOnly` and `TestReq002SnapshotJSON` | verified | Only the running non-hub entry reaches the job and the close. |
| REQ-002 AC-2 | `TestReq002CloseFailureContinues` and `TestReq002SnapshotCloseFailureExits1` | verified | The other two read `closed`, the first reads `close-failed`, and the exit code is 1. |
| REQ-002 AC-3 | `TestReq002OpenJobRefusesNewSnapshot`, and ran `ccl snapshot` over a job in the phase `closed` | verified | Exit 1 with `a job is still open. Run ccl restore`, and the job file stayed in `closed`. |
| REQ-002 usage | Ran `ccl snapshot extra` | verified | Prints the usage line and exits 2. |
| REQ-002 empty | Ran `ccl snapshot` and `ccl snapshot --json` with no registry | verified | Exit 0. The text reads `no running sessions`, and the JSON holds an empty `sessions` list. |
| REQ-003 AC-1 | `TestReq003StopAfterAnyPointReopensEachSessionOnce` | verified | The test stops a run at each of its 11 write and call points in turn. After a restore, each of 2 sessions opened once and reads `reopened`. |
| REQ-003 AC-2 | The same test, at the points `reopen:a` and `reopen:b` | verified | A stop after a successful reopen and before the write ends with one open and the state `reopened`. |
| REQ-003 AC-3 | `TestReq003MissingRepoSkippedAndFailedReopenRetries` and `TestReq003RestoreFailureExits1AndRetries` | verified | `skipped` and `reopen-failed` appear, the job stays in `reopening`, and the exit code is 1. A second restore reopens the failed session and the job reads `done`. |
| REQ-003 no job | Ran `ccl restore` and `ccl restore --json` with no job file | verified | Exit 0. The text reads `No job is waiting.` and the JSON holds `"idle":true`. |
| REQ-003 usage | Ran `ccl restore x` | verified | Prints the usage line and exits 2. |
| Defect found | Ran `ccl restore` over a job with no sessions | failed, then fixed | The output began with a blank line. `TestReq003RestoreOfAnEmptyJobPrintsNoBlankLine` pins the fix, and a rerun printed `The job reads done.` |
| Chart: a real `ccl snapshot` then `ccl restore` closes and reopens real sessions | Needs the Automation grant and a claude.ai login | not-verifiable | The human runs it and records the result. |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. |

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 90.7% statement coverage.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
