---
title: "Risk Register - Open a session with Remote Control"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.6.0"
---
# Risk Register - Open a session with Remote Control

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000010-open-session
**Version:** 0.6.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | Two `ccl open` calls race for one default name. | low | low | `Registry.Add` fails on a repeat name, and `Open` closes its window and retries with the next suffix. | open |
| R-002 | technical | The registry write fails after the window opens, which leaves an untracked window. | low | medium | `Open` closes the window when `Add` fails. | open |
| R-003 | security | A name with a quote or a control character reaches the launcher or the window title. | low | high | The name rule rejects it first, and the terminal adapter quotes each argument. | open |
| R-004 | operational | The session waits on a folder-trust prompt that nobody sees. | medium | low | The output says the session awaits trust. | accepted |
| R-005 | technical | The real `claude` rejects the argument set. | low | medium | The human-verified real-window check runs the command. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Claude Code accepts `--session-id`, `--name`, and `--remote-control` together. | The window shows a claude error. | open |
| A-002 | A git repo holds `.git` as a folder or a file. | `ccl open` refuses a valid repo. | open |
