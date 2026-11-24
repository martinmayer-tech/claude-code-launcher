---
title: "Requirement: REQ-003 - Doctor checks"
summary: "ccl doctor reports ok, warn, or fail for each check with a fix."
status: "active"
version: "0.12.0"
---
# Requirement: REQ-003 - Doctor checks

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Source:** US-003
**Priority:** must-have

## User Story

As a human, I want each health check to report ok, warn, or fail with a fix, so that I know what to repair.

## Functional Requirements
- Each check reports a `status` of `ok`, `warn`, or `fail`, a `detail`, and a `fix` when the status is not `ok`. `--json` also keeps `ok`, which is false only for `fail`.
- The doctor exits 1 when any check fails, and 0 for `ok` and `warn` only.
- A `Check.Run` error of type `*CheckError` sets the level and the fix. Any other error is `fail`.
- The `claude-code` check needs `brew list --cask` to show `claude-code@latest` or `claude-code`, and reports the version from `claude --version`. A missing cask or binary is `fail`.
- The `claude-auth` check passes when `claude auth status` exits 0. Otherwise it fails with the fix `claude auth login`.
- The `remote-control` check passes when `claude --help` lists `remote-control`. Otherwise it warns.
- The `sleep-assertion` check passes when `pmset -g assertions` shows `PreventUserIdleSystemSleep` or `PreventSystemSleep` as 1. Otherwise it warns with the fix `caffeinate -s`.
- The `window-restore` check passes when `defaults read com.apple.Terminal NSQuitAlwaysKeepsWindows` returns `0`. A value of `1` or an unset key warns.
- The `install` check warns when the binary or the agent plist is missing.
- Every program runs through `lifecycle.Runner` with an argument array.

## Acceptance Criteria
- [ ] AC-1: The levels
  - Given a fake runner that returns each command's good and bad output
  - When `ccl doctor --json` runs
  - Then each check holds a `status` of `ok`, `warn`, or `fail`, and each non-`ok` check holds a `fix`
- [ ] AC-2: The exit code
  - Given one failing check, and then one warning only
  - When the doctor runs
  - Then the first exits 1 and the second exits 0
- [ ] AC-3: Each system check
  - Given a good and a bad output for `brew`, `claude`, `pmset`, and `defaults`
  - When each check runs
  - Then it reports the level that its requirement names

## Dependencies
- none.

## Input Validation

- [ ] Input source: the output of read-only system commands
- [ ] Allowed character pattern: parsed with fixed substring tests
- [ ] maximum length: the detail keeps the first 200 characters
- [ ] Failure behaviour: an unreadable output gives `fail` or `warn` with a fix
- [ ] Logging policy: the detail holds no token
