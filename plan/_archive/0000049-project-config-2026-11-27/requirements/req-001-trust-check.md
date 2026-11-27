---
title: "Requirement: REQ-001 - Trust check"
summary: "Refuses a folder that Claude Code has not trusted, and fails closed."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Trust check

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user, I want `ccl project add` to refuse an untrusted folder, so that `ccl` never opens one.

## Functional Requirements
- The check reads `~/.claude.json` and finds the `projects` entry for the folder's own path.
- The check passes only when that entry has `hasTrustDialogAccepted: true`.
- A trusted parent folder does not count.
- If the file is missing, or has no `projects` key, or the entry has no flag, the check fails. The error names the file and the key it looked for.
- The check never writes `~/.claude.json`.

## Acceptance Criteria
- [ ] AC-1: Parent trust does not count
  - Given a fake `~/.claude.json` that trusts `/work` and has no entry for `/work/app`
  - When the check runs for `/work/app`
  - Then it fails and names `/work/app`
- [ ] AC-2: Missing key fails closed
  - Given a fake `~/.claude.json` with no `projects` key
  - When the check runs
  - Then it fails and the error names the file and the key `projects`
- [ ] AC-3: A trusted entry passes
  - Given a fake `~/.claude.json` where `/work/app` has `hasTrustDialogAccepted: true`
  - When the check runs for `/work/app`
  - Then it passes

## Dependencies
- None.
