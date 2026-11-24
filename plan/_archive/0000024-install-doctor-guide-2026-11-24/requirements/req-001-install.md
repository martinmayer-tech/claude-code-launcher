---
title: "Requirement: REQ-001 - Install"
summary: "ccl install places a signed binary, the hub folder, and the launch agent, then runs the probes."
status: "active"
version: "0.12.0"
---
# Requirement: REQ-001 - Install

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Source:** US-001
**Priority:** must-have

## User Story

As a human, I want one command to place a signed binary and set up the hub, so that setup takes one step.

## Functional Requirements
- `ccl install` copies the running binary to `{home}/.local/bin/ccl` through a temp file and a rename, with mode `0755`. It creates `{home}/.local/bin` with mode `0755` when absent.
- Install signs the copy with `/usr/bin/codesign --force --sign {id} {path}`. The id is `-` unless the environment sets `CCL_SIGN_ID`.
- Install rejects a `CCL_SIGN_ID` that fails `^[A-Za-z0-9][A-Za-z0-9 ._()@:-]{0,127}$`. It rejects it before any write and exits 2.
- If signing fails, install removes the copy and returns the error.
- Install writes the hub folder with `hub.Install` and the supervisor agent with `hub.Agent.Install`. The agent runs the fixed path.
- Install refuses while an update or restart job is open.
- Install runs the three Terminal probes and prints each result. A failed probe never fails install. `--no-probe` skips them.
- Install is safe to run twice.
- Any argument other than `--no-probe` exits 2 with the usage line.

## Acceptance Criteria
- [ ] AC-1: Files and signing
  - Given a temporary HOME and a fake runner
  - When `Install` runs with `CCL_SIGN_ID` unset
  - Then the binary exists at the fixed path with mode `0755`, the runner saw `codesign --force --sign - {path}`, and the hub folder and the agent plist exist
- [ ] AC-2: The signing identity
  - Given `CCL_SIGN_ID` holds `Developer ID Application: A B (T1)`, and then one that holds a semicolon
  - When `Install` runs
  - Then the first reaches `codesign` as one argument, and the second returns a usage error with no file written
- [ ] AC-3: Failure paths
  - Given a failing `codesign`, and then an open job
  - When `Install` runs
  - Then the first leaves no binary and the second writes nothing and names the job

## Dependencies
- REQ-004 for the probes.

## Input Validation

- [ ] Input source: the `CCL_SIGN_ID` variable and the arguments
- [ ] Allowed character pattern: `^[A-Za-z0-9][A-Za-z0-9 ._()@:-]{0,127}$`
- [ ] maximum length: 128 characters
- [ ] Failure behaviour: usage error before any write
- [ ] Logging policy: the output names the identity and holds no secret
