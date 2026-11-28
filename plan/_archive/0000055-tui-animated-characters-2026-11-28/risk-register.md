---
title: "Risk Register - Animated kawaii characters in the TUI"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Animated kawaii characters in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Version:** 0.17.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A kaomoji glyph measures differently in `go-runewidth` and in Terminal | medium | low | Pad each character to one width, test every frame, and swap a glyph that fails. | open |
| R-002 | operational | Animation timers keep the program busy while idle | low | low | Start a timer only while a character animates, and test the idle case. | open |
| R-003 | technical | Coverage falls below the 80% gate | low | medium | Test the model with fakes and keep the frame code in plain functions. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Terminal.app draws each glyph at the width that `go-runewidth` reports | A row shifts by one column | open |
| A-002 | The registry keeps an exited session after a close | The ghost row carries the wave | open |
