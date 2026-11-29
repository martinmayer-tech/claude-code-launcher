---
title: "Risk Register - Piyo and a waiting state in the TUI"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Piyo and a waiting state in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Version:** 0.21.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A later Claude Code release changes the session file | medium | low | Any read or decode failure leaves `running`. | open |
| R-002 | technical | A kaomoji glyph measures differently in Terminal | low | low | A width test and the images check each frame. | open |
| R-003 | operational | A snapshot drops a waiting session | high | high | `Status.Live()` and a lifecycle test. | open |
| R-004 | security | The reader exposes data from the session files | low | medium | The reader decodes `sessionId` and `status` only. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | The session file `sessionId` equals the id that `ccl` passes with `--session-id` | The status stays `running` | open |
| A-002 | Claude Code writes `status: "waiting"` while it waits for input | The status stays `running` | open |
