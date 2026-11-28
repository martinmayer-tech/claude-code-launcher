---
title: "Risk Register - Remove the hub"
summary: "Technical and operational risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Remove the hub

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Version:** 0.17.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | The cleanup deletes the wrong folder | low | high | It joins fixed names to the data folder, and a test checks each path. | open |
| R-002 | operational | An old hub window stays open and joins the next snapshot | medium | low | The quirks file says so. The human closes the window. | open |
| R-003 | technical | Coverage falls below the 80% gate after the tests go with the code | low | medium | Test the cleanup with a fake runner. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | An old `sessions.json` that holds `"hub": true` loads without error | `ccl list` fails on an old install | open |
| A-002 | `launchctl bootout` of an absent job fails with a non-zero exit | The cleanup ignores it, so no effect | open |
