---
title: "Risk Register - Waiting sessions show how long"
summary: "Risks of showing the wait time."
status: "active"
version: "0.1.0"
---
# Risk Register - Waiting sessions show how long

**Feature:** 0000120-waiting-sessions-show-how-long
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A Claude Code release renames `statusUpdatedAt` | low | low | The row shows `waiting` with no time | accepted |
| R-002 | operational | A tty change rewrites a waiting entry and restarts its wait | low | low | The next status change gives a true start | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-002 | `statusUpdatedAt` marks the last status change | An external wait time reads wrong | open |
