---
title: "Risk Register - Sessions match by session id"
summary: "Risks of the session-id match and the hub cleanup."
status: "active"
version: "0.1.0"
---
# Risk Register - Sessions match by session id

**Feature:** 0000099-sessions-match-by-session-id
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A live session whose command line holds no id reads `exited` | low | medium | `ccl` opens every tracked session with `--session-id` or `--resume` | mitigated |
| R-002 | technical | A session id that starts like another id matches it | low | medium | The match compares whole tokens | mitigated |
| R-003 | operational | An install test writes the real `sessions.json` | low | high | The test uses a temporary data folder | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Claude Code keeps the session id in the command line of the running process | A live session reads `exited` | open |
