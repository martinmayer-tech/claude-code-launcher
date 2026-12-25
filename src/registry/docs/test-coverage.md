# Test coverage: registry

Statement coverage of the package is 92.0%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `registry_test.go` |
| REQ-002 | `TestReq002*` in `registry_test.go` |
| REQ-003 | `TestReq003*` in `reconcile_test.go` |
| REQ-004 | `TestReq004*` in `registry_test.go` |
| Match by session id | `TestReq001ReusedTTYMatchesBySessionID` and `TestReq001NamesSessionForms` in `reconcile_test.go` |
| 0000111 REQ-001 | `TestReq001External*` and `TestReq001DefaultAliveCheck` in `external_test.go` |
| 0000120 REQ-001 | `TestReq001ExternalStatusUpdatedAt` in `external_test.go` |
| Remove by repo path | `TestReq002RemoveByRepoPath*` in `registry_test.go` |
| 0000121 REQ-001 | `TestReq001Restart*` in `restart_test.go`, and `TestReq001ListRestart` in `src/cli/restart_list_test.go` |
| 0000130 REQ-001 | `TestReq001External*TTY*`, `TestReq001ExternalKeeps*`, and `TestReq001PsProber*` in `external_test.go` |
| 0000130 REQ-002 | `TestReq002*` in `reconcile_test.go` |
| 0000137 REQ-002 | `TestReq002AnExitedEntryReturns*`, `TestReq002OnlyTheLatestExitedRowReturns`, and `TestReq002AReturnedRowKeepsTheOtherRowExited` in `reconcile_test.go` |
| 0000137 REQ-003 | `TestReq003*` in `external_test.go` |
| 0000131 REQ-001 | `TestReq001FailedFirstCheckKeepsRestartMark`, `TestReq001FailedCheckKeepsUpdatedAt`, and `TestReq001FailedCheckLeavesExitedRowAlone` in `restart_test.go` |

The crash test injects a fault before the rename. The concurrency test runs 20 handles on one folder.
