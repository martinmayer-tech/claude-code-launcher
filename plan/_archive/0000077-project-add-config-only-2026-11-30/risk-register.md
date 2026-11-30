---
title: "Risk Register - Project add saves config only"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Project add saves config only

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000077-project-add-config-only
**Version:** 0.22.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A doc or test still names the old behaviour | medium | low | Grep for `first session`, `windowId`, and `Terminal window` before ship. | open |
| R-002 | operational | A script reads `sessionId` or `windowId` from the JSON | low | low | The chart accepts the break. The changelog records it. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | No script reads `sessionId` or `windowId` from the `project add` JSON | That script breaks | open |
