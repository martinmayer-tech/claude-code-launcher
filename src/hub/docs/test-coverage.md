# Test coverage: hub

Statement coverage of the package is 86.9%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `files_test.go` |
| REQ-002 | `TestReq002*` in `start_test.go`, and `TestReq002*` in `src/cli/hub_test.go` |
| REQ-003 | `TestReq003*` in `start_test.go`, and `TestReq003*` in `src/cli/hub_test.go` |
| REQ-004 | `TestReq004*` in `start_test.go` |
| Step 37 REQ-002 | `TestReq002HubStart*Status*` in `src/cli/hub_test.go` |

## Supervisor (step 11)

| Requirement | Tests |
|-------------|-------|
| Step 11 REQ-001 | `TestReq001*` in `supervisor_test.go`, and `TestReq001*` in `src/cli/hub_supervisor_test.go` |
| Step 11 REQ-002 | `TestReq002*` in `supervisor_test.go`, and `TestReq002*` in `src/cli/hub_supervisor_test.go` |
| Step 11 REQ-003 | `TestReq003*` in `supervisor_test.go`, and `TestReq003*` in `src/cli/hub_supervisor_test.go` |
| Step 11 REQ-004 | `TestReq004*` in `agent_test.go`, and `TestReq004*` in `src/cli/hub_supervisor_test.go` |

The lock calls have their own tests in `src/lifecycle/exports_test.go`. The agent plist test runs `plutil -lint` and skips when the program is absent. A fake `launchctl` stands in for the real one.

No test calls `claude` or `osascript`. Tests use the terminal fake, a fake process list, and a temporary registry.

The real run needs a claude.ai login and an Automation grant. The unattended step did not run it. The result stays pending until the human records it.

## Supervisor stops (step 39)

| Requirement | Tests |
|-------------|-------|
| Step 39 REQ-001 | `TestReq001*Stopped*`, `TestReq001TwoHours*`, and `TestReq001TimeDoesNotClear*` in `supervisor_test.go`, and `TestReq001HubEnsureFourthFailure*` in `src/cli/hub_supervisor_test.go` |
| Step 39 REQ-002 | `TestReq002ClearStopped*` in `supervisor_test.go`, and `TestReq002HubStartClears*` in `src/cli/hub_test.go` |
| Step 39 REQ-003 | `TestReq003FailedOpen*` in `start_test.go` |
| Step 39 REQ-004 | `TestReq004HubEnsure*` in `src/cli/hub_test.go` |
