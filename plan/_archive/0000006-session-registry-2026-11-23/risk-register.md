---
title: "Risk Register - Session registry"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.2.0"
---
# Risk Register - Session registry

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Version:** 0.2.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | Two processes write at once and one loses an entry. | medium | high | Each change reads and writes under an `flock` lock. A 20-writer test proves it. | open |
| R-002 | technical | A crash mid-write corrupts the file. | low | high | The registry writes a temp file, calls `fsync`, and renames. A fault-injection test proves it. | open |
| R-003 | technical | A window title change makes a live session read `window-lost`. | medium | medium | Matching uses the tty first and falls back to the window id and title. | open |
| R-004 | security | Another local user reads session ids and repo paths. | low | medium | The folder is `0700` and the file is `0600`. A test checks both modes. | open |
| R-005 | operational | A later release changes the schema and an old `ccl` overwrites the file. | low | high | The registry fails on an unknown `schemaVersion` and never writes. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `syscall.Flock` works on the `macos-latest` runner. | The concurrency test fails and the step swaps the lock call. | open |
| A-002 | A `tty` value such as `/dev/ttys003` identifies one Terminal tab. | Reconciliation misreads status and a later step adjusts the match. | open |
