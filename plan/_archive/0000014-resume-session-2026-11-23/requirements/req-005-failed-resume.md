---
title: "Requirement: REQ-005 - Failed-resume handling"
summary: "A resume that exits within 10 seconds retries once with --settings and then fails."
status: "active"
version: "0.4.0"
---
# Requirement: REQ-005 - Failed-resume handling

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Source:** US-005
**Priority:** must-have

## User Story

As an operator, I see a failure when the session exits within 10 seconds, so that a dead window never counts as a success.

## Functional Requirements
- After `Terminal.Open`, `Resume` watches the window tty for 10 seconds with an injected clock and an injected check of `claude` on that tty.
- If `claude` is gone before the 10 seconds end, the attempt failed.
- After a failed first attempt, `Resume` closes the window and opens a second one with the extra argument pair `--settings` and `{"remoteControlAtStartup":true}`.
- `Resume` writes a registry entry only after an attempt survives. After a failed second attempt, `Resume` closes the window and returns `ErrResumeFailed`. The command exits 1.
- If the first attempt survives 10 seconds, `Resume` opens no second window.

## Acceptance Criteria
- [ ] AC-1: Early exit then fallback
  - Given a first window whose `claude` exits after 3 seconds and a second that stays
  - When the operator resumes a session
  - Then the second launcher holds the `--settings` pair and the command succeeds
- [ ] AC-2: Two early exits
  - Given two windows whose `claude` exits after 3 seconds
  - When the operator resumes a session
  - Then the command exits 1, closes both windows, and leaves no registry entry
- [ ] AC-3: Healthy first attempt
  - Given a window whose `claude` stays for 10 seconds
  - When the operator resumes a session
  - Then the fake terminal opened exactly one window

## Dependencies
- REQ-003
