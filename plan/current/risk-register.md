---
title: "Risk Register - Reopen sessions after a restart"
summary: "Risks of marking and reopening sessions."
status: "active"
version: "0.1.0"
---
# Risk Register - Reopen sessions after a restart

**Feature:** 0000121-reopen-sessions-after-a-restart
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | The first reconcile after a boot cannot list windows, so the entry reads `unknown` and gets no flag | low | medium | The human reopens it with `r` | accepted |
| R-002 | operational | An older `ccl` rewrites `sessions.json` and drops the flag | low | low | The install replaces the binary | accepted |
| R-003 | technical | Two reopen runs at once open a session twice | low | medium | The job lock and the open-session check | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | One flagged session reads in the singular | One text change | open |
| A-002 | `ccl restore` exits 1 when a flagged session does not reopen | A script sees a failure | open |
