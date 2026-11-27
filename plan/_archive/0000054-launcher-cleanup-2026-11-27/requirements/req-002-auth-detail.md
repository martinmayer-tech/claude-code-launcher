---
title: "Requirement: REQ-002 - Doctor auth detail"
summary: "The claude-auth doctor check prints a readable detail from the JSON of claude auth status."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Doctor auth detail

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user, I run `ccl doctor`, so that the `claude-auth` line reads `logged in with claude.ai`.

## Functional Requirements
- The check parses the output of `claude auth status` as JSON.
- If `loggedIn` is true and `authMethod` is a non-empty string, the detail is `logged in with {authMethod}`.
- Otherwise the detail is the raw first line, as before, and the check passes. This follows the chart decision for a JSON that lacks the expected field.
- The detail never includes the email, organisation, or any other field.
- A non-zero exit still fails the check with the fix `claude auth login`.

## Acceptance Criteria
- [ ] AC-1: Real JSON gives a readable detail
  - Given a fake `claude` that prints the real JSON with `loggedIn` true and `authMethod` `claude.ai`
  - When the `claude-auth` check runs
  - Then the detail is `logged in with claude.ai`
- [ ] AC-2: Unexpected output falls back
  - Given a fake `claude` that prints `Logged in as a@b.c`
  - When the check runs
  - Then the detail is `Logged in as a@b.c` and the check passes

## Dependencies
- The `claude auth status` output format.

## Input Validation

- [ ] Input source: the stdout of `claude auth status`
- [ ] Allowed character pattern: any text. The code reads only two JSON fields.
- [ ] maximum length: 200 characters, the existing `clipDetail` limit applies to the raw fallback
- [ ] Failure behaviour: fall back to the raw first line and pass
- [ ] Logging policy: the email and organisation are never printed
