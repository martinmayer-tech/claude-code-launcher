# Verification report

The run started no server and opened no Terminal window. It ran the Go tests, which drive `Reconcile` against fake window and process listers and a temporary registry.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| AC-1: failed first check | `go test ./src/registry -run TestReq001FailedFirstCheckKeepsRestartMark -v` | verified | After a failed first check the row read `unknown`. A later check found it exited and set `endedAtRestart`. The test failed before the code change. |
| AC-2: old exited row | `go test ./src/registry -run TestReq001FailedCheckLeavesExitedRowAlone -v` | verified | A failed check left the exited row `exited`. A later check left `endedAtRestart` false. |
| AC-3: live row | `go test ./src/registry -run TestReq001FailedCheckKeepsUpdatedAt -v` | verified | A failed check stored `unknown` and kept the old `updatedAt`. |
| Unknown row that exits | `go test ./src/registry -run TestReq001RestartMarksWaitingWindowLostAndUnknown -v` | verified | An `unknown` row from before the boot gained the mark on exit. |
| Real reboot | none | not-verifiable | A real reboot with Terminal restore needs the human. The tests use a fake boot time. |
