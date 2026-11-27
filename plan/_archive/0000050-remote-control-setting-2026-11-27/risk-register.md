---
title: "Risk Register - Remote Control as a per-project setting"
summary: "Technical and security risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Remote Control as a per-project setting

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Version:** 0.14.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | security | A read error or an unknown value turns Remote Control on | low | high | Only the exact text `on` turns it on. Every other case means off. A test covers each case. | open |
| R-002 | technical | The folder lookup misses a project, so Remote Control stays off | low | low | The lookup compares the given and the resolved path. The failure is private. | open |
| R-003 | technical | An older `sessions.json` entry has no `remoteControl` field | certain | low | A missing field reads as false. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `ccl open` takes a repo name or a folder, so the code finds the project by path | An unmatched project opens with the flag off | open |
