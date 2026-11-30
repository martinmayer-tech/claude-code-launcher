---
title: "Risk Register - Project actions and two panes in the TUI"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Project actions and two panes in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Version:** 0.23.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | Click rows drift from the drawn rows | medium | low | One geometry function serves the view and the hit test. A test clicks each row. | open |
| R-002 | technical | The `textinput` package would add a module that the chart does not list | high | low | The step uses a small `field` type and starts no blink timer. | mitigated |
| R-003 | operational | A glyph draws as a box in `freeze` | medium | low | Pass a `--font.file` that holds the glyph, or note the gap in the PR. | open |
| R-004 | operational | A script parses the old footer or usage line | low | low | The chart accepts the break. The changelog records it. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Nobody else uses the footer or the `ccl project` usage line | A script that parses them breaks | open |
| A-002 | A session matches its project by folder path | A session of a symlinked path shows under `Other sessions` | open |
