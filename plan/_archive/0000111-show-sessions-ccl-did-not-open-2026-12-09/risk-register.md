---
title: "Risk Register - Show sessions ccl did not open"
summary: "Risks of reading the session files of Claude Code."
status: "active"
version: "0.1.0"
---
# Risk Register - Show sessions ccl did not open

**Feature:** 0000111-show-sessions-ccl-did-not-open
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A Claude Code release changes the session file, so no external row shows | medium | low | The reader skips a file that does not decode, and the rest of `ccl` works as before | accepted |
| R-002 | technical | A stale file with a reused pid shows a session that is gone | low | low | The row has no write path. A dead pid hides it, and the next read drops it | accepted |
| R-003 | security | The reader exposes a field that the file holds beyond the four that `ccl` needs | low | medium | The decoder struct names four fields only, and a test checks that no other field reaches the row | mitigated |
| R-004 | operational | `enter` finds no window for the tty of the pid | medium | low | `FocusExternal` returns an error that names the session, and the status line shows it | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Claude Code keeps `pid`, `sessionId`, `cwd`, and `status` in the session file | No external row shows | open |
| A-002 | `ps -o tty=` reports the tty of the Terminal window that runs the session | `enter` shows an error | open |
