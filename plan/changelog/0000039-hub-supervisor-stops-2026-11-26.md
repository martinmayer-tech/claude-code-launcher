# Changelog (0000039-hub-supervisor-stops, 26 Nov 2026)

**Feature:** Hub supervisor stops after failed starts
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `Ensure` writes the state `stopped` after 3 starts inside the backoff window with no hub running. It opens nothing while that state holds.
- `ccl hub start` clears the stopped state and the start history.
- A start that opens a window and then fails closes that window through the terminal interface.
- `ccl hub ensure` prints that the supervisor stopped and names `ccl hub start` as the fix. It exits 0.
- ADR-0000022 records the decision. ADR-0000015 now records the change as an amendment.

## Why

On 2026-11-26 the supervisor opened a Terminal window every 10 minutes for a hub that could never start. Each failed start left its window open.

## Deviations

- `ErrUnhealthy`, `ActionUnhealthy`, and `StateUnhealthy` are gone. The stopped state replaces them, and `ccl hub ensure` exits 0 when stopped.

## Validation results

- `go test -race ./...`, `golangci-lint`, `gofumpt`, and `scripts/file-gates.sh` pass.
- The human checks a real failed start on the MacBook, because it opens real windows.

## Skipped phases

None.
