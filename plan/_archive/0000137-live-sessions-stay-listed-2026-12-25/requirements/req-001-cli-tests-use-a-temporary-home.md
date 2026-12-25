---
title: "Requirement: REQ-001 - The cli tests use a temporary home"
summary: "The cli test package points HOME at a temporary folder and stops when the ccl data folder resolves outside it."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - The cli tests use a temporary home

**Feature:** 0000137-live-sessions-stay-listed
**Source:** US-001
**Priority:** must-have

## User Story

As a developer, I run `go test ./...`, so that my own ccl session list stays unchanged.

## Functional Requirements
- `TestMain` in `src/cli` sets `HOME` and `CLAUDE_CONFIG_DIR` to a temporary folder before any test runs.
- `TestMain` checks that `registry.DefaultDir` resolves inside that folder. If it doesn't, the package exits 1 with a message and runs no test.
- `newJobEnv` also replaces `newLister` with a registry in its own temporary folder.

## Acceptance Criteria
- [ ] AC-1: real data stays unchanged
  - Given a checksum of the real `sessions.json`
  - When `go test ./...` runs
  - Then the checksum stays the same
- [ ] AC-2: the guard fails closed
  - Given a data folder that resolves outside the temporary folder
  - When the guard checks it
  - Then the guard returns an error that names the folder

## Dependencies
- none
