---
title: "Requirement: REQ-001 - Update status file"
summary: "The job writes update.json with both versions and the outcome, and no secret or Remote Control URL."
status: "active"
version: "0.10.0"
---
# Requirement: REQ-001 - Update status file

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000018-update-restart
**Source:** US-001
**Priority:** must-have

## User Story

As an operator, I need a status file with both versions and the outcome, so that I can see what the update did.

## Functional Requirements
- The file `update.json` sits beside `job.json`, with mode `0600` in a folder of mode `0700`.
- The file holds `schemaVersion`, `id`, `kind`, `state`, `outcome`, `cask`, `versionBefore`, `versionAfter`, `startedAt`, `finishedAt`, and `detail`.
- The job writes the file with `state` set to `running` before its first step. It writes `done` after the restore.
- Every write goes through a temp file, an `fsync`, and a rename.
- The `outcome` holds `upgraded`, `unchanged`, `failed`, `timeout`, `not-installed`, or `restarted`.
- The job cuts any process output to 4 KiB and drops each line that holds `http` before it writes `detail`.

## Acceptance Criteria
- [ ] AC-1: The file records both versions and the outcome
  - Given a fake brew that upgrades and a fake `claude` that prints two versions
  - When the job runs
  - Then `update.json` holds both versions, the outcome `upgraded`, and the state `done`
- [ ] AC-2: A Remote Control URL never reaches the file
  - Given a fake brew that prints a line with `https://claude.ai/code/session_x`
  - When the upgrade fails
  - Then `detail` holds no `http` text
- [ ] AC-3: The file has private modes
  - Given a fresh data folder
  - When the job writes the file
  - Then the folder has mode `0700` and the file has mode `0600`

## Dependencies
- The registry folder from `registry.DefaultDir`.

## Input Validation

- [ ] Input source: process output of `brew` and `claude`
- [ ] Allowed character pattern: version strings keep only the first line, up to 64 characters
- [ ] maximum length: 4 KiB for `detail`
- [ ] Failure behaviour: an unreadable version records an empty string and the job continues
- [ ] Logging policy: no URL and no token reaches the file or the log
