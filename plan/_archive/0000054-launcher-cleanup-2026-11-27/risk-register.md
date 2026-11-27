---
title: "Risk Register - Launcher cleanup and doctor auth detail"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Launcher cleanup and doctor auth detail

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Version:** 0.12.5
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | The prune removes the launcher of a window that Terminal has not yet started | low | medium | Skip files younger than one minute. Remove nothing when the window list fails. | open |
| R-002 | security | A crafted file name or symlink in the launcher folder makes the prune remove a file outside it | low | high | Match the exact name `launcher-{uuid}.sh` with a valid uuid. Use `Lstat` and skip anything that is not a regular file. | open |
| R-003 | operational | `ccl list` slows down because of the extra window list | medium | low | Reuse one window list for the prune. Accept one extra osascript call. | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | The window title carries the launcher uuid | The prune keeps or removes the wrong launcher | open |
| A-002 | `claude auth status` prints JSON with `loggedIn` and `authMethod` | The detail falls back to the raw first line | open |
