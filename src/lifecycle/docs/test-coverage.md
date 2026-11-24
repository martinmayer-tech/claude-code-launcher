# Test coverage: lifecycle

Statement coverage of the package is 85.0%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `state_test.go`, `lock_test.go`, and `job_test.go` |
| REQ-002 | `TestReq002*` in `job_test.go`, and `TestReq002Snapshot*` in `src/cli/snapshot_test.go` |
| REQ-003 | `TestReq003*` in `job_test.go`, and `TestReq003Restore*` in `src/cli/restore_test.go` |

`TestReq003StopAfterAnyPointReopensEachSessionOnce` records every write and call of a run, stops a fresh run at each one in turn, restores, and counts the opens. The torn-write test injects a fault before the rename.
