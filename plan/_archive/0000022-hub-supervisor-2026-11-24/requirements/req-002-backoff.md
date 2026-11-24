---
title: "Requirement: REQ-002 - Back off"
summary: "After three starts in ten minutes, ensure writes hub unhealthy to hub-health.json and opens nothing."
status: "active"
version: "0.11.0"
---
# Requirement: REQ-002 - Back off

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I want a limit of three starts in ten minutes, so that a broken hub opens no endless windows.

## Functional Requirements
- `Ensure` records the time of each start in `hub-health.json` before it calls `Start`. A failed start counts.
- Before a start, `Ensure` drops recorded starts older than 10 minutes.
- If three starts remain, `Ensure` writes `state: unhealthy` and `detail: hub unhealthy`, opens nothing, and returns `ErrUnhealthy`. `ccl hub ensure` exits 1.
- When the hub runs, `Ensure` writes `state: ok` and keeps the recorded starts.
- An unreadable or invalid `hub-health.json` counts as an empty history, and `Ensure` rewrites it.
- The file has mode `0600` in a folder with mode `0700`. It holds no URL and no token.

## Acceptance Criteria
- [ ] AC-1: The fourth failure opens nothing
  - Given three starts within the last 10 minutes and a hub that is gone
  - When `Ensure` runs
  - Then the fake terminal opens no window, the file holds `hub unhealthy`, and `Ensure` returns `ErrUnhealthy`
- [ ] AC-2: Old starts expire
  - Given three starts that are all older than 10 minutes
  - When `Ensure` runs
  - Then the fake terminal opens one window and the file holds one start
- [ ] AC-3: Recovery and bad files
  - Given a running hub, or a `hub-health.json` that is not valid JSON
  - When `Ensure` runs
  - Then the file reads `ok` with its starts kept, or `Ensure` starts the hub and rewrites the file with mode `0600`

## Dependencies
- REQ-001.

## Input Validation

- [ ] Input source: `hub-health.json`, a file that the same component wrote
- [ ] Allowed character pattern: JSON with schema version 1
- [ ] maximum length: the reader stops at 64 KiB
- [ ] Failure behaviour: treat an unreadable file as an empty history
- [ ] Logging policy: the detail text holds no URL
