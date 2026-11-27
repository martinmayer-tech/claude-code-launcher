---
title: "Risk Register - Project config and ccl project commands"
summary: "Technical and security risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Project config and ccl project commands

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Version:** 0.13.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | Claude Code changes the layout of `~/.claude.json`, so the trust check refuses every folder | medium | medium | The check fails closed and names the file and key. Docs name the key it reads. | open |
| R-002 | security | A project name with a path separator reaches a path join and escapes `projects/` | low | high | The name rule `^[A-Za-z0-9._-]+$` runs before any join. A test covers `../x`. | open |
| R-003 | technical | Two `ccl project add` calls race on one name | low | low | `os.Mkdir` fails for an existing folder, so the second call fails. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `~/.claude.json` holds `projects` keyed by folder path, with a boolean `hasTrustDialogAccepted` | The check refuses every folder | open |
| A-002 | A symbolic link can make a folder path differ from its key | The check refuses a trusted folder | open |
