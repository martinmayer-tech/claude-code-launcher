# Test coverage: lifecycle

Statement coverage of the package is 89.3%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `state_test.go`, `lock_test.go`, and `job_test.go` |
| REQ-002 | `TestReq002*` in `job_test.go`, and `TestReq002Snapshot*` in `src/cli/snapshot_test.go` |
| REQ-003 | `TestReq003*` in `job_test.go`, and `TestReq003Restore*` in `src/cli/restore_test.go` |
| Step 9 REQ-001 | `TestReq001*` in `status_test.go` and `update_test.go` |
| Step 9 REQ-002 | `TestReq002*` in `brew_test.go` and `update_test.go` |
| Step 9 REQ-003 | `TestReq003Hub*` and `TestReq003JobFile*` in `hub_test.go` |
| Step 9 REQ-004 | `TestReq004*` in `launchd_test.go`, and `TestReq004*` in `src/cli/update_test.go` |
| Step 37 REQ-001 | `TestReq001StatusPath*` in `status_test.go`, and `TestReq001HubStarter*` in `src/cli/hub_test.go` |
| Step 11 REQ-003 | `TestReq003TakeLock*` and `TestReq003JobOpen*` in `exports_test.go` |
| 0000121 REQ-002 | `TestReq002Exclusive*` in `restart_reopen_test.go` |

`TestReq003StopAfterAnyPointReopensEachSessionOnce` records every write and call of a run, stops a fresh run at each one in turn, restores, and counts the opens. The torn-write test injects a fault before the rename.

The timeout test starts a real shell that starts a real `sleep`. It checks that the group stop ends both and runs in under 2 seconds. Every other upgrade test uses a fake runner and an injected timeout. The plist test runs `plutil -lint` and skips when the program is absent. A fake `launchctl` stands in for the real one, because CI has no GUI session.
