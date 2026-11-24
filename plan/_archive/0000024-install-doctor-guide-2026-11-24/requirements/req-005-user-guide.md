---
title: "Requirement: REQ-005 - User guide"
summary: "docs/user-guide.md explains the install, the Remote Control security model, the lid limit, and recovery."
status: "active"
version: "0.12.0"
---
# Requirement: REQ-005 - User guide

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Source:** US-005
**Priority:** must-have

## User Story

As a human, I want a guide to the security model and recovery, so that I know the limits of the tool.

## Functional Requirements
- `docs/user-guide.md` explains install, uninstall, and `ccl doctor`.
- The guide states the Remote Control security model: what the phone can reach, what protects the account, and what the hub allowlist denies.
- The guide states the lid-closed-on-battery limit and the `caffeinate` workaround.
- The guide gives a recovery step for each doctor failure and for a stuck job.
- The guide follows the writing standards.

## Acceptance Criteria
- [ ] AC-1: The sections
  - Given `docs/user-guide.md`
  - When a test reads it
  - Then it holds the headings `Security model`, `Lid closed on battery`, and `Recovery`
- [ ] AC-2: The install steps
  - Given the guide
  - When a test reads it
  - Then it names `ccl install`, `ccl uninstall`, `ccl doctor`, and `CCL_SIGN_ID`

## Dependencies
- REQ-001, REQ-002, REQ-003.

## Input Validation

- [ ] Input source: not applicable
- [ ] Allowed character pattern: not applicable
- [ ] maximum length: not applicable
- [ ] Failure behaviour: not applicable
- [ ] Logging policy: the guide holds no token and no URL with a secret
