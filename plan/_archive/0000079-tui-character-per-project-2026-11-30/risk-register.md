---
title: "Risk Register - More animation for the TUI characters"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - More animation for the TUI characters

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Version:** 0.24.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | Sprite lines shift the row geometry that mouse clicks use | medium | medium | The sprite lives in `rightContent`, so each session row's line index includes it. A test clicks a row with the sprite shown. | open |
| R-002 | operational | A glyph draws as a box in `freeze` | medium | low | Pass a `--font.file` that holds the glyph, or note the gap in the PR. | open |
| R-003 | technical | More timers wake the program too often | low | low | The burst and the transitions run on the animation timer, which stops when nothing animates. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | A screen of 24 rows and 80 columns holds the sprite and the lists | The sprite pushes a session row off the screen | open |
| A-002 | Terminal draws the glyphs that the existing faces use | A sprite shows a box | open |
