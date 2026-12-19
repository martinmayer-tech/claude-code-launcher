# Test coverage: sessions

Statement coverage of the package is 89.1%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `open_test.go`, and `TestReq001*` in `src/cli/open_test.go` |
| REQ-002 | `TestReq002*` in `open_test.go`, and `TestReq002*` in `src/cli/open_test.go` |
| REQ-003 | `TestReq003*` in `open_test.go` |
| Step 6 REQ-001 | `TestReq001*` in `src/cli/list_test.go`, and `TestReq001WindowSourceAdapts` in `close_test.go` |
| Step 6 REQ-002 | `TestReq002*` in `close_test.go`, and `TestReq002*` in `src/cli/close_test.go` |
| Step 6 REQ-003 | `TestReq003*` in `close_test.go`, and `TestReq003*` in `src/cli/close_test.go` |

| 0000054 REQ-001 | `TestReq001Prune*` in `prune_test.go` |
| 0000110 REQ-001 | `TestReq001PruneExited*` in `prune_exited_test.go`, and `TestReq001List*` in `src/cli/list_test.go` |
| 0000132 REQ-001 | `TestReq001Exited*` and `TestReq001RunningRowFindsWindowByTTY` in `close_test.go` |

No test calls `claude` or `osascript`. Tests use the terminal fake, a temporary registry, fake processes, and a fake clock that never waits.

The real run needs a claude.ai login and an Automation grant. The unattended step did not run it. The result stays pending until the human records it.
