---
title: "Risk Register - A more colourful TUI"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - A more colourful TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Version:** 0.25.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A reset code from a face or a badge ends the highlight bar early | medium | medium | The bar sets its background again after each reset. A test reads the codes after a face. | open |
| R-002 | technical | The header or a badge changes the row geometry that mouse clicks use | low | medium | The header keeps one line and one blank line. A badge keeps its width. The click tests run unchanged. | open |
| R-003 | operational | A glyph draws as a box in `freeze` | low | low | Pass a `--font.file` that holds the glyph, or note the gap in the PR. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Terminal answers the background colour request | The TUI keeps the dark palette on a light terminal | open |
| A-002 | A background colour shows as a bar in Terminal | The selected row keeps only its `> ` marker | open |
