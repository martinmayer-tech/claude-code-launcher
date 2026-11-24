---
title: "Risk Register - Install, doctor, and user guide"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.12.0"
---
# Risk Register - Install, doctor, and user guide

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000024-install-doctor-guide
**Version:** 0.12.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | An Automation prompt blocks a probe. | medium | low | Each probe times out after 30 seconds and reports `fail` with a fix. | open |
| R-002 | operational | Uninstall deletes the data folder with the session registry. | medium | medium | `--keep-data` keeps it, and the guide says so. | accepted |
| R-003 | security | `CCL_SIGN_ID` carries text that reaches a shell. | low | high | The pattern check runs first, and the runner passes an argument array. | open |
| R-004 | technical | A signing identity does not exist, so `codesign` fails. | low | low | Install removes the copy and reports the error. | open |
| R-005 | technical | The Remote Control check misreads `claude --help`. | medium | low | The check warns and never fails. | accepted |
| R-006 | technical | The window-restore key differs between macOS versions. | medium | low | The check warns and never fails. | accepted |
| R-007 | operational | `~/.local/bin` is not on the `PATH`. | medium | low | The install check names the folder, and the guide shows the line to add. | open |
| R-008 | security | A probe file holds a token or a URL. | low | high | A probe file holds a status, a detail, and a fix only. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `claude --help` lists `remote-control` when the feature exists. | The check warns, and the human reads the fix. | open |
| A-002 | `NSQuitAlwaysKeepsWindows` controls Terminal window restore. | The check warns for no reason. | open |
| A-003 | `claude -p` runs one allowed Bash tool call. | The hub probe reports `fail` with a fix. | open |
