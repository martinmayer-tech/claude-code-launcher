---
title: "Risk Register - Terminal adapter"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.2.0"
---
# Risk Register - Terminal adapter

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Version:** 0.2.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | security | A repo name breaks the launcher quoting and runs a command. | low | high | Every value sits in single quotes. A test runs the launcher with hostile values and a stub command. | open |
| R-002 | security | User text enters AppleScript source. | low | high | The scripts are fixed embedded files. A test compares each written file to its embedded source. | open |
| R-003 | technical | Real Terminal differs from the fake. | medium | medium | One contract suite runs against both. The human records the real run. | open |
| R-004 | operational | The Automation grant is missing, so every call fails. | medium | medium | Error -1743 maps to a permission error that names the setting. | open |
| R-005 | operational | A call never returns and blocks the caller. | low | medium | Every call runs under a timeout. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `/usr/bin/osascript` exists on macOS. | The adapter returns a clear error. | open |
| A-002 | Terminal reports a window id and a tab tty through AppleScript. | The human-run real suite fails and the step records it. | open |
