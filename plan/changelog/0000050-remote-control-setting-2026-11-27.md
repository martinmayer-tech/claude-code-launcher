# Changelog (0000050-remote-control-setting, 27 Nov 2026)

**Feature:** Remote Control as a per-project setting
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- Each project folder can hold a `remote-control` file. The text `on` turns Remote Control on. A missing file or any other text means off.
- `ccl project set {name} remote-control on` and `off` write the setting.
- `ccl open`, `ccl resume`, and `ccl restore` pass `--remote-control` only when the folder's project has the setting on. A folder with no project opens with it off.
- A resume follows the project's current setting, not the setting of the old session.
- Each `sessions.json` entry holds a `remoteControl` field. A missing field reads as false.
- `ccl list` shows an `RC` column. `ccl project list` shows the setting after each path.
- The hub session keeps Remote Control on when `ccl restore`, `ccl update`, or `ccl restart` reopens it.
- ADR-0000025 records the decision.

Breaking: `ccl open` and `ccl resume` no longer start Remote Control by default. Run `ccl project set {name} remote-control on` for each project that needs it.

## Why

`ccl open` and `ccl resume` always started Claude Code with `--remote-control`. Anyone who controls the phone app could then drive each session. The human treats this as an attack vector and wants a choice for each project.

## Deviations

`src/lifecycle/job.go` changed, which the plan did not list. A restore reopens the hub through the same resume call, so the job now asks for Remote Control on a hub reopen. Without that change the hub would lose Remote Control after `ccl restore`.

## Validation results

- `go test -race ./...`, `golangci-lint`, `gofumpt`, and `govulncheck` pass. Coverage is 90.7%.

## Skipped phases

None.
