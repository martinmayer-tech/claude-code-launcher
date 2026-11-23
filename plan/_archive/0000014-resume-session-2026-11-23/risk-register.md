---
title: "Risk Register - Resume a past session"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.4.0"
---
# Risk Register - Resume a past session

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Version:** 0.4.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | The transcript format drifts. | medium | medium | The reader skips unknown records and keeps the rest. Fixture tests cover unknown types. | open |
| R-002 | technical | `--resume` with `--remote-control` leaves Remote Control off. | medium | medium | One retry with `--settings`. The human verifies the real run. | open |
| R-003 | security | A session id or name reaches a shell as code. | low | high | The id matches a strict pattern. The terminal launcher single-quotes every value. | open |
| R-004 | security | The command prints private prompt text. | low | medium | Output holds ids, titles, and an 80 character prompt preview only. | open |
| R-005 | operational | A session runs outside ccl and the open check misses it. | medium | low | The check scans claude processes for the id and checks the registry tty. | open |
| R-006 | operational | A large transcript slows the list. | low | low | The reader reads 128 KiB at most from each file. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Conversation records carry `cwd` and `sessionId`, and a `-p` run has `entrypoint` `sdk-cli`. | The reader lists a `-p` run or skips a session. | open |
| A-002 | `claude --resume {id}` finds a session from the folder it starts in. | The human-run check fails and the step records it. | open |
