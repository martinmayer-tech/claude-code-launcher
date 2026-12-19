---
title: "Risk Register - Resumed sessions show once"
summary: "Risks of the process match."
status: "active"
version: "0.1.0"
---
# Risk Register - Resumed sessions show once

**Feature:** 0000130-resumed-sessions-show-once
**Version:** 0.36.1
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|-------------|------------|--------|------------|--------|
| R-001 | technical | A claude started later on the reused tty of a live row takes that row's id | low | low | An exited row never takes an id, and the row reads exited once its claude ends | open |
| R-002 | operational | One extra `ps` call for each session file on each reconcile slows a refresh | low | low | The call reads one pid and returns at once | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A-001 | A resume inside Claude Code keeps the process, its pid, and its tty | The match finds nothing and the second row stays | open |
| A-002 | `ps -o tty=,command= -p {pid}` gives the tty name and command line on macOS | The probe returns an error and the match stops | open |
