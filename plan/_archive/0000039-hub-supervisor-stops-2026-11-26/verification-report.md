# Verification report - 0000039-hub-supervisor-stops

## Setup

The agent built `ccl` with `go build ./src/cli/cmd/ccl`. It ran the binary with a temporary `HOME` that held a stopped `hub-health.json`. The tests run with fakes and an injected clock.

## Criteria

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 third failure stops the supervisor | `go test -race` | verified | `TestReq001TwoHoursOpenAtMostThreeWindows` passed with 3 windows over 120 minutes |
| REQ-001 AC-2 time does not clear the state | `go test -race` | verified | `TestReq001TimeDoesNotClearTheStoppedState` passed |
| REQ-002 AC-1 start clears the state | `go test -race` | verified | `TestReq002HubStartClearsTheStoppedState` passed |
| REQ-002 AC-2 the supervisor works again | `go test -race` | verified | `TestReq002ClearStoppedResetsTheStateAndTheStarts` passed |
| REQ-003 AC-1 a failed open leaves no window | `go test -race` | verified | `TestReq003FailedOpenClosesTheWindowItOpened` passed |
| REQ-003 AC-2 other windows stay | `go test -race` | verified | The same test found the unrelated window open |
| REQ-004 AC-1 the text names the fix | Built binary, `ccl hub ensure` | verified | Exit 0. The output named the stopped supervisor and `ccl hub start` |
| REQ-004 AC-2 the JSON names the action | Built binary, `ccl hub ensure --json` | verified | Exit 0. The field `action` read `stopped` |
| Real failed start on the MacBook | Run the built binary | not-verifiable | A real start opens a real Terminal window. The human checks it after `ccl install` |
