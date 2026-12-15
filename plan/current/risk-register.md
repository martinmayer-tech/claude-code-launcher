---
title: "Risk Register - Wide project names fit the row"
summary: "One low risk: a wider name rule would reopen the defect."
status: "active"
version: "0.1.0"
---
# Risk Register - Wide project names fit the row

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000133-wide-project-names-fit-the-row
**Version:** 0.36.1
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A later change widens `ValidName`, so an emoji name reaches the row with a width mismatch. | low | low | The change that widens the rule files a new entry and fixes `layout.go` with `lipgloss.Width`. | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Every project name reaches the TUI through `Store.List`. | A name that bypasses the store could still overfill the row. | open |
