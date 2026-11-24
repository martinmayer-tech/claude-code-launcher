---
title: "Risk Register - Update and restart as a launchd job"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.10.0"
---
# Risk Register - Update and restart as a launchd job

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000018-update-restart
**Version:** 0.10.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A timeout leaves a brew child running. | low | medium | The runner starts brew in its own process group and stops the group. A test with a real grandchild pins it. | open |
| R-002 | operational | The hub fails to reopen, and the caller never returns. | low | high | The job keeps the hub as `reopen-failed`, exits 1, and `ccl restore` retries it. | open |
| R-003 | security | Brew output with a Remote Control URL reaches the status file or the log. | medium | high | The job cuts output to 4 KiB and drops each line that holds `http`. A test pins it. | open |
| R-004 | operational | `launchctl bootstrap` fails outside a GUI session. | medium | low | The command prints the `launchctl` output and exits 1 with no job started. | accepted |
| R-005 | technical | The job closes the hub window before the status file reads `done`. | medium | low | The job runs on with no window, and the file sits on disk. | accepted |
| R-006 | technical | A loaded launchd label stays after the job ends. | low | low | The job runs `launchctl bootout` and ignores a failure. A label with no running process costs nothing. | accepted |
| R-007 | security | A hostile id or path reaches the plist. | low | medium | The id comes from `crypto/rand`. The plist writer escapes every string. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `launchctl bootstrap gui/{uid}` works from a Terminal session. | `ccl update` prints the error and starts no job. | open |
| A-002 | `claude --version` prints the version first. | The status file holds a wrong string. The outcome stays right. | open |
