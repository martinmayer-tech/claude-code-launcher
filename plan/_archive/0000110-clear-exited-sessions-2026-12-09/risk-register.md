---
title: "Risk Register - Clear exited sessions"
summary: "Risks of removing exited session entries."
status: "active"
version: "0.1.0"
---
# Risk Register - Clear exited sessions

**Feature:** 0000110-clear-exited-sessions
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A live session reads `exited` for a moment and loses its entry | low | low | The entry only records a window. `ccl resume` reads the transcript, and the prune removes no other status | accepted |
| R-002 | technical | The first-load drop and a second `ccl` process write the registry together | low | low | `Registry.Remove` takes the registry lock, as every write does | mitigated |
| R-003 | operational | A press of `x` removes the wrong row after a refresh moves the cursor | low | low | The confirmation holds the session name, and the second press removes that name | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `updatedAt` stays fixed once a session reads `exited` | The 7-day clock restarts, and an old entry stays longer | open |
