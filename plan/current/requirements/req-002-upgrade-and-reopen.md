---
title: "Requirement: REQ-002 - Upgrade and reopen"
summary: "The job finds the cask, upgrades it with a timeout, and reopens every session whatever the result."
status: "active"
version: "0.10.0"
---
# Requirement: REQ-002 - Upgrade and reopen

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000018-update-restart
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I need a job that closes all sessions, upgrades, and reopens them. It reopens them even if the upgrade fails.

## Functional Requirements
- The job runs `brew list --cask` and picks `claude-code@latest`, then `claude-code`.
- With neither cask, the job skips the upgrade and records the outcome `not-installed`.
- The upgrade runs `brew upgrade --cask {cask}` with `HOMEBREW_NO_AUTO_UPDATE=1`, in its own process group, with a 10-minute timeout.
- A timeout stops the whole process group and records `timeout`. A non-zero exit records `failed`.
- A zero exit records `upgraded` when the two versions differ and `unchanged` when they match.
- The job runs `claude --version` before and after the upgrade.
- The job snapshots and closes every session, runs the upgrade, then restores. The restore runs after every outcome.
- `ccl restart` runs the same steps and skips the cask lookup and the upgrade. Its outcome reads `restarted`.

## Acceptance Criteria
- [ ] AC-1: Success, failure, and timeout reopen every session
  - Given three running sessions and a fake brew
  - When the fake succeeds, fails, or exceeds the timeout
  - Then the job reopens all three sessions each time
- [ ] AC-2: No cask skips the upgrade
  - Given a `brew list --cask` result with no Claude cask
  - When the job runs
  - Then the outcome reads `not-installed`, no upgrade runs, and every session reopens
- [ ] AC-3: A timeout stops the process group
  - Given a real child process that starts a grandchild and sleeps
  - When the runner times out
  - Then neither process runs

## Dependencies
- REQ-001 (the status file), REQ-003 (the hub order), and step 8 (`Job.Snapshot` and `Job.Restore`).

## Input Validation

- [ ] Input source: the output of `brew list --cask`
- [ ] Allowed character pattern: a cask name matches the exact strings `claude-code@latest` and `claude-code`
- [ ] maximum length: none
- [ ] Failure behaviour: a failed `brew list` records `not-installed` with the error in `detail`
- [ ] Logging policy: the job runs fixed argument arrays and no shell
