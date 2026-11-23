---
title: "Requirement: REQ-005 - Contract suite"
summary: "One suite runs against the fake always and against real Terminal when CCL_E2E=1."
status: "active"
version: "0.3.0"
---
# Requirement: REQ-005 - Contract suite

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Source:** US-005
**Priority:** must-have

## User Story

As a maintainer, I run one suite against the fake and the real Terminal, so that both behave alike.

## Functional Requirements
- One contract function takes a `Terminal` factory and checks open, title, tty, launcher file, close, and a second close.
- A test runs the suite against the fake in every run.
- A test runs the suite against the AppleScript adapter with an emulated Terminal runner in every run.
- A test runs the suite against the AppleScript adapter with real Terminal only when `CCL_E2E=1`. Otherwise it skips and says why.
- The real run closes every window it opens, also after a failure.
- The human records the real run result. The test report states it as human-verified.

## Acceptance Criteria
- [ ] AC-1: Fake passes
  - Given the contract suite and the fake
  - When `go test` runs
  - Then every contract case passes
- [ ] AC-2: Real run is opt-in
  - Given `CCL_E2E` is unset
  - When `go test` runs
  - Then the real-Terminal test skips and names `CCL_E2E=1`
- [ ] AC-3: Hostile name through the contract
  - Given a repo name and a working folder with quotes, spaces, `$()`, and backticks
  - When the suite opens a window with them
  - Then the title holds the name unchanged, the launcher quotes the folder as one word, and the open call succeeds

## Dependencies
- REQ-001
- REQ-002
- REQ-003
- REQ-004
