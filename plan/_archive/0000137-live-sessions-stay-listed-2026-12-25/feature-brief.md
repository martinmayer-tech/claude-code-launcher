---
title: "Feature Brief - live sessions stay listed"
summary: "Stop the tests from changing the real session list, and bring back a row that reads exited while its session runs."
status: "draft"
version: "0.1.0"
---
# Feature Brief - live sessions stay listed

**Feature ID:** 0000137-live-sessions-stay-listed

## Business Goal

A live session can vanish from `ccl list` and the TUI. A test run on the same Mac can cause this fault, because three tests write to the real `sessions.json`. This feature stops the cause and repairs the affected rows.

## Features

| Feature | User Stories | Priority | Wave |
|---------|--------------|----------|------|
| Tests leave real data alone (0000135) | As a developer, I run `go test ./...`, so that my own session list stays unchanged | must-have | 1 |
| A live session shows again (0000136) | As a ccl user, I see every live session, so that a wrong `exited` row never hides one | must-have | 1 |

## Evidence

- On 2026-12-19, the tests at `01bb946` set a live row to `exited` in a throwaway home folder.
- The real row `claude-code-launcher-4` held the same wrong values. Its process, pid 35602, was running.
- `newJobEnv` in `src/cli/snapshot_test.go` replaces `newJob` only. The restore command then opens the default registry.
- `judge` in `src/registry/reconcile.go` never returns an `exited` row to `running` through the session file.
- `External` in `src/registry/external.go` skips every id that a row holds, whatever the row's status.

## Constraint

Feature 0000130 chose that an exited row never takes a new session id (REQ-002 AC-3). This feature keeps that rule.
