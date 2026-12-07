# Changelog (0000099-sessions-match-by-session-id, 07 Dec 2026)

**Feature:** Sessions match by session id
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `Registry.Reconcile` counts an entry with a session id as running only when a `claude` command line on its tty holds that id. An entry with no id keeps the old rule.
- The registry gains `RemoveByRepoPath`.
- `ccl install` drops the session entry for the old hub folder through the registry (ADR-0000039).
- The `registry` component version is 0.3.2, and the `install` component version is 0.13.1.

## Why

macOS hands the same tty names to new windows after Terminal restarts. A stale entry then read `running` because an unrelated `claude` process held its old tty. The old `hub` entry stayed in the registry after the hub install ended.

## Deviations

- The `cli` test fakes now report one command line per registry entry, with its session id. They reported a bare `claude` before.

## Validation results

- `go test ./...` passes in every package.
- `golangci-lint run ./...` reports 0 issues.

## Skipped phases

None.
