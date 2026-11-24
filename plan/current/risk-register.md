---
title: "Risk Register - List and close sessions"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.7.0"
---
# Risk Register - List and close sessions

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000012-list-close-sessions
**Version:** 0.7.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A close types `/exit` into a tab that runs another program. | low | high | The tty check refuses unless a `claude` process names the session id. It also refuses on any non-shell process. | open |
| R-002 | technical | `SIGTERM` ends a session that has unsaved state. | low | medium | The close sends it only after 15 seconds of silence after `/exit`. | open |
| R-003 | technical | A process survives `SIGTERM`, so the window stays open. | low | medium | The close fails with `ErrStillRunning` and leaves the entry `running`. | open |
| R-004 | operational | Terminal automation is denied, so no window list exists. | medium | low | `ccl list` shows `unknown`. `ccl close` returns `ErrPermission` and signals nothing. | accepted |
| R-005 | security | A hostile session name or id reaches AppleScript or `kill`. | low | high | The AppleScript files are fixed and take argv. The close signals only pids that `ps` reports on the tty. | open |
| R-006 | technical | The session-id match drifts from the real `claude` argv. | low | medium | The match covers `--session-id`, `--resume`, and their `=` forms, and a test pins each. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Claude Code exits when it reads `/exit` on its terminal input. | Every close takes the `SIGTERM` path after 15 seconds. | open |
| A-002 | `ps -t {tty}` lists the `claude` process of a tab. | A live session reads as ended, and the close skips `/exit`. | open |
