# Changelog (0000051-remove-repo-search, 28 Nov 2026)

**Feature:** Remove repos.json and the root search
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl open` and `ccl resume` take a project name from `ccl project list`. An unknown name fails and names `ccl project add`.
- `ccl repos` is gone. `ccl project list` replaces it.
- The `repos` component and its data contract for `~/.ccl/repos.json` are gone.
- No shipped code reads `~/.ccl/`. A test guards this.
- `ccl` ignores an old `~/.ccl/repos.json` and never deletes it.
- ADR-0000026 records the decision and supersedes ADR-0000009.

Breaking: `ccl repos` no longer exists, and `ccl open` and `ccl resume` no longer search a root folder. Run `ccl project add` for each folder you open.

## Why

The human wants `ccl` to open only projects that they added and that Claude Code trusts. The root search and the repo config had no purpose once projects existed.

## Deviations

- The hub allowlist in `src/hub/files.go` named `ccl repos`, so the step narrowed it.
- The human dropped REQ-004, the `ccl doctor` warning for an old `repos.json`.
- U-cli and U-docs logged `Done:` with no RED line. The step added late RED and GREEN lines from real runs and a docs test. The postmortem `plan/postmortems/2026-11-28-unit-done-without-red-in-step-3.md` records the gap.

## Validation results

- `go test -race ./...`, `golangci-lint`, and the file gates pass. Coverage is 90.2%.
- A clean clone passes `go test ./...`.
- `ccl` ran against a fake home. Terminal.app checks stay not-verifiable in an unattended session.

## Skipped phases

None.
