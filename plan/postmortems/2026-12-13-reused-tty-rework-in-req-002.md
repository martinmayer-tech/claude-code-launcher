---
title: "Postmortem: 2026-12-13 - Reused tty rework in REQ-002"
summary: "The first REQ-002 code let a reused tty hide a session marked by a restart, and the reviewer then found stale flags."
status: "closed"
---
# Postmortem: 2026-12-13 - Reused tty rework in REQ-002

> Path: `plan/postmortems/2026-12-13-reused-tty-rework-in-req-002.md`. Written by `ravintio-postmortem`.
> Blameless: a cause names a gap in a process, check, standard, or tool. Never name a person or an agent.
> Copy no credential from a log. Name the file and the line instead.

**Trigger:** P2 self-correction (REQ-002)
**Feature:** 0000121
**Date:** 2026-12-13

## Summary

The first REQ-002 code made resume skip a marked session when a new window held the same tty. The run fixed it inside P2, and a review cycle then cleared stale flags. Neither fault shipped.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-10T22:46:20Z | The implementer unit finishes with tests that pass. | `plan/current/build-log.md`, `Done: REQ-002 implementer` |
| 2026-12-10T22:46:20Z | The run logs a rework: a reused tty made resume skip a marked session. | `plan/current/build-log.md`, `Rework:` line |
| 2026-12-10T22:46:20Z | The fix lands with `restart_tty_test.go`. | `src/resume/restart_tty_test.go`, commit `a04839b` |
| 2026-12-10T22:48:29Z | The reviewer finds that close and resume leave the flag set. | `plan/current/build-log.md`, `Improve:` line |

First missed chance to catch it: the REQ-002 test-writer unit. Its tests did not use a tty that another window already held.

## 5 whys

1. Resume skipped a marked session when another window held its tty.
2. Resume matched a live window by tty before it read the restart flag.
3. The tests built each session with a unique tty, so the clash never arose.
4. The requirement text names the restart mark and says nothing about tty reuse after a reboot.
5. The test-writer step has no checklist of environment facts, such as tty reuse after a reboot, that a restart feature must cover.

**Gap:** the requirement and test-writing steps hold no prompt for identifiers that the operating system recycles across a reboot.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Resume reads the restart flag before it matches a tty. A test covers a reused tty. | done | step 3 | `src/resume/`, `src/resume/restart_tty_test.go` | `go test ./src/resume/` | `a04839b` |
| preventive | Close skips the tty lookup for an exited entry. This is the same recycled identifier in `src/sessions/`. | filed | the human | `src/sessions/close.go` | a test of close on an exited entry with a reused tty | 0000126 |
| detective | none, because the reviewer unit found the second fault in P2 before validation. | none | none | none | none | none |
