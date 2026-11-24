---
title: "Risk Register - Hub session"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.6.0"
---
# Risk Register - Hub session

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000020-hub-session
**Version:** 0.6.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | security | The allowlist grants a command beyond the five named, or `close --all` runs with no prompt. | low | high | A test pins the three lists. The human checks the prompt in a real hub. | open |
| R-002 | security | A tool output tells the hub to run a command or read a repo file. | medium | high | `CLAUDE.md` forbids both. The allowlist limits what the hub can run. | open |
| R-003 | technical | A resumed hub has no saved conversation, so `--resume` fails. | low | medium | The window shows the error. Step 11 restarts the hub. | accepted |
| R-004 | technical | Two `ccl hub start` calls race. | low | low | `Registry.Add` fails for the second call. It closes its window. | open |
| R-005 | technical | The registry write fails after the window opens. | low | medium | `Start` closes the window when the write fails. | open |
| R-006 | operational | The hub folder holds files from an older binary. | low | medium | Every start rewrites the three files. | open |
| R-007 | security | The update status file holds terminal escape codes. | low | low | `Start` removes control characters and cuts the text at 4096 bytes. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Claude Code accepts `--remote-control Launcher` with `--name hub`. | The window shows a claude error. | open |
| A-002 | Claude Code applies deny, then ask, then allow. | `close --all` runs without a prompt. | open |
| A-003 | Claude Code reads `.claude/settings.json` and the skill from its working folder. | The hub asks for each command. | open |
