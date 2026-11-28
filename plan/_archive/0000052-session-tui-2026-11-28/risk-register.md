---
title: "Risk Register - TUI to control sessions"
summary: "Technical and security risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - TUI to control sessions

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Version:** 0.16.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | security | Three new modules and their dependencies widen the supply chain surface | medium | medium | Pin exact versions, run `govulncheck` in CI, and list each linked module in the licence file. | open |
| R-002 | operational | The 2-second refresh runs `osascript` on each tick | medium | low | The chart accepted the cost. The refresh runs only while the TUI runs. | open |
| R-003 | technical | Coverage falls below the 80% gate | medium | medium | Test the model with a fake backend and keep the views in plain functions. | open |
| R-004 | technical | The TUI starts with no terminal and a script hangs | low | high | `ccl` prints help when standard output isn't a terminal or `--json` is set. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Standard output is a terminal when the human runs `ccl` alone | The program prints help instead of the TUI | open |
| A-002 | The module proxy serves the three modules in CI | The build fails and the step stops | open |
