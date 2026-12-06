---
title: "Risk Register - Project names from the path"
summary: "Risks of the new default name."
status: "active"
version: "0.1.0"
---
# Risk Register - Project names from the path

**Feature:** 0000090-project-names-from-path
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | A script expects the old default name of a nested folder | low | low | `--name` keeps the old name | accepted |
| R-002 | security | A path part with unsafe characters reaches a path join | low | medium | The joined name passes the name rule first | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Two folders that give one name are rare | The second add fails until the user passes `--name` | open |
| A-002 | The typed path matches the case on disk | The project takes the folder name | open |
