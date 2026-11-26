# Verification report - 0000037-hub-reads-update-status

## Setup

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran the new tests with `-race` and `-count=1`. The tests use fake windows and a temporary `HOME`.

## Criteria

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 path matches the written file | CLI test run | verified | `TestReq001StatusPathMatchesTheWrittenFile` passed |
| REQ-001 AC-2 hub wiring uses the export | CLI test run | verified | `TestReq001HubStarterUsesTheLifecycleStatusPath` passed |
| REQ-002 AC-1 a written status shows | `ccl hub start` through `Run` with fakes | verified | `TestReq002HubStartShowsTheStatusThatLifecycleWrote` passed. The output held `Update status:` and the version field |
| REQ-002 AC-2 a missing file shows nothing | `ccl hub start` through `Run` with fakes | verified | `TestReq002HubStartWithNoStatusFileShowsNoStatus` passed |
| REQ-003 AC-1 no stale name | Search of `src/` and `docs/` | verified | The search finds `update-status` only in ADR-0000015, ADR-0000021, the decisions index, and the chart's migration record. Each one names the old file as history. No hub doc or manifest names it |
| Real `ccl hub start` on the MacBook | Run the built binary | not-verifiable | The run opens a real Terminal window. The human checks it after `ccl install` |
