---
title: "Requirement: REQ-004 - Launchd launch"
summary: "ccl update and ccl restart write a plist, bootstrap it, and return a job id at once."
status: "active"
version: "0.10.0"
---
# Requirement: REQ-004 - Launchd launch

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000018-update-restart
**Source:** US-004
**Priority:** must-have

## User Story

As an operator, I need `ccl update` and `ccl restart` to return a job id at once. The caller then exits before the job closes its window.

## Functional Requirements
- Each command takes no argument and prints the job id. The JSON form prints `{"id","kind"}`.
- The id holds 16 lowercase hex digits from `crypto/rand`.
- The launcher creates the `logs/` and `jobs/` folders before anything else, with mode `0700`.
- The plist at `jobs/{id}.plist` has mode `0600`. It holds the label `com.ccl.job.{id}`, `RunAtLoad`, and the absolute `ccl` path with `job-run`, the kind, and the id.
- The plist sets `PATH` and `HOME` and names the stdout and stderr files in `logs/`.
- The launcher runs `launchctl bootstrap gui/{uid} {plist}` and returns after it exits 0. A failure exits 1 with the `launchctl` output.
- The launcher refuses with `ErrJobOpen` while `job.json` holds a job that is not `done`.
- `ccl --help` omits `job-run`. After the final status write, the `job-run` command runs `launchctl bootout gui/{uid}/{label}` and ignores a failure.

## Acceptance Criteria
- [ ] AC-1: The command returns after the bootstrap
  - Given a fake `launchctl` that records its calls
  - When the operator runs `ccl update`
  - Then the command prints the id and the fake saw one `bootstrap` call
- [ ] AC-2: The plist is valid
  - Given a plist for a job id
  - When `plutil -lint` reads it
  - Then it exits 0, and the plist holds only absolute paths
- [ ] AC-3: An open job refuses
  - Given a `job.json` in the phase `closed`
  - When the operator runs `ccl restart`
  - Then the command exits 1 with `ErrJobOpen` and runs no `launchctl` call

## Dependencies
- REQ-001, REQ-002, and REQ-003.

## Input Validation

- [ ] Input source: the command line and the executable path
- [ ] Allowed character pattern: no argument. The id matches `^[0-9a-f]{16}$`. The plist escapes every string it writes.
- [ ] maximum length: the id holds 16 characters
- [ ] Failure behaviour: exit 2 for an argument, exit 1 for any refusal or `launchctl` failure
- [ ] Logging policy: the error repeats the `launchctl` output once
