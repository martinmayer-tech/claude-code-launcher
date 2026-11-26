---
title: "Risk Register - Hub supervisor stops after failed starts"
summary: "Technical and operational risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Hub supervisor stops after failed starts

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Version:** 0.12.3
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | The stray-window close shuts a hub window that a concurrent `ccl hub start` opened. | low | medium | The close only touches windows with a `ccl:hub:` title that appeared after a snapshot taken before `Open`. | open |
| R-002 | operational | The supervisor stays stopped and the human never notices. | medium | medium | `ccl hub ensure` prints the stopped state and the fix `ccl hub start` in every run, so the log line shows it. | open |
| R-003 | technical | An old binary reads the `stopped` value and treats it as unhealthy. | medium | low | Old readers already treat an unknown state as unhealthy. The schema version stays 1. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | A window that a failed `Open` leaves shows in `List` with a `ccl:hub:` title. | The close finds nothing and the window stays. | open |
