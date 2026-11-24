---
title: "Requirement: REQ-004 - Login launch agent"
summary: "ccl hub agent install writes and loads a launch agent that runs ccl hub ensure at load and each minute."
status: "active"
version: "0.11.0"
---
# Requirement: REQ-004 - Login launch agent

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Source:** US-004
**Priority:** must-have

## User Story

As a phone user, I want a launch agent to run the check, so that no one runs it by hand.

## Functional Requirements
- `Agent.Install` writes `com.ccl.hub-supervisor.plist` in the LaunchAgents folder with mode `0600`.
- The plist has the label `com.ccl.hub-supervisor`, the arguments `{exe} hub ensure`, `RunAtLoad` true, and `StartInterval` 60.
- The plist sets `HOME` and `PATH`. It sends output to `{ccl dir}/logs/hub-supervisor.log`. It escapes every value as XML.
- `Install` runs `launchctl bootout` for a loaded copy, then `launchctl bootstrap gui/{uid} {plist}`. It ignores a `bootout` failure and returns a `bootstrap` failure.
- `Agent.Remove` runs `launchctl bootout` and deletes the plist. It ignores a missing plist and a `bootout` failure.
- `Install` rejects a relative executable path.
- `ccl hub agent install` and `ccl hub agent remove` print the plist path. Any other argument exits 2 with the usage line.

## Acceptance Criteria
- [ ] AC-1: The plist content
  - Given a fake runner and a temporary LaunchAgents folder
  - When `Install` runs
  - Then the plist holds the label, `hub` and `ensure` as arguments, `RunAtLoad`, and `StartInterval` 60, and `plutil` accepts it when `plutil` exists
- [ ] AC-2: The launchctl calls
  - Given a fake runner
  - When `Install` and then `Remove` run
  - Then the runner saw `bootout`, `bootstrap gui/{uid}`, and `bootout`, and the plist no longer exists
- [ ] AC-3: Bad input
  - Given a relative executable path, or `ccl hub agent` with an unknown word
  - When `Install` or the command runs
  - Then `Install` fails and writes nothing, and the command exits 2

## Dependencies
- REQ-001.

## Input Validation

- [ ] Input source: the executable path and the folders from the command wiring
- [ ] Allowed character pattern: absolute paths only
- [ ] maximum length: not applicable
- [ ] Failure behaviour: return an error before any write
- [ ] Logging policy: the plist holds no token and no URL
