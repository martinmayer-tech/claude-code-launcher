---
title: "Risk Register - Standard help for every ccl command"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Standard help for every ccl command

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Version:** 0.19.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A help flag hides an argument that a command needs | low | low | No command takes a value equal to a help flag, and a table test covers each command. | open |
| R-002 | technical | Coverage falls below the 80% gate | low | medium | Test every page and the dispatch paths. | open |
| R-003 | operational | A page drifts from the real flags of its command | medium | low | A test checks each flag that a page lists against the command. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | No command takes a value equal to `-h` or `--help` | That value shows help and does not run | open |
| A-002 | No existing test reads a usage error beyond its `usage:` text | A test needs an update | open |
