# Changelog (0000077-project-add-config-only, 30 Nov 2026)

**Feature:** Project add saves config only
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- Breaking: `ccl project add` no longer opens a session window. It checks trust, saves the project, and prints `Added project {name} ({path}). Run 'ccl open {name}' to start a session.`
- Breaking: the `--json` output of `ccl project add` holds `name` and `path`. It no longer holds `sessionId` or `windowId`.
- The `ccl --help` line, the `project` page, and the `project add` page say that add opens no window.
- `src/projects/docs/interface-contract.md`, the `cli` docs, and the user guide match the new behaviour.
- The `project add` open-failure message and its two tests are gone, because add no longer opens a session.

## Why

On 2026-11-30 the human added 14 projects and got 14 session windows. Add now saves config only, and `ccl open` starts a session.

## Deviations

None.

## Validation results

- `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes. Coverage is 91.3%.

## Skipped phases

None.
