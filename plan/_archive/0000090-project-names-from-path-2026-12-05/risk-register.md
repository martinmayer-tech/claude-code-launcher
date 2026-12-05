---
title: "Risk Register - Project names from the path"
summary: "Risks of the default name and the projects folder setting."
status: "active"
version: "0.1.0"
---
# Risk Register - Project names from the path

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Version:** 0.26.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | Two folders give one joined name, such as `a/b-c` and `a-b/c` | low | low | The store refuses a taken name, and `--name` overrides it | accepted |
| R-002 | technical | A path part holds a space, so the joined name fails the name rule | low | low | The error points to `--name` | accepted |
| R-003 | operational | A script relies on the old default name of a nested folder | low | medium | The changelog states the new rule, and `--name` fixes a name | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | The path case of the projects folder matches the case of the added folder | A differently cased path gets the folder name only | open |
