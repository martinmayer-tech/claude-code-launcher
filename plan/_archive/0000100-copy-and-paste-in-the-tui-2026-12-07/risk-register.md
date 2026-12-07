---
title: "Risk Register - Copy and paste in the TUI"
summary: "Risks of paste handling and copy on select."
status: "active"
version: "0.1.0"
---
# Risk Register - Copy and paste in the TUI

**Feature:** 0000100-copy-and-paste-in-the-tui
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | A selection across the two panes copies text from both | medium | low | The status line shows the count, and a drag inside one line copies one line | accepted |
| R-002 | technical | The reverse-video overlay breaks an escape sequence on a styled line | low | medium | The overlay cuts by cell and a test checks the plain text stays the same | mitigated |
| R-003 | security | A test writes the real clipboard | low | medium | Tests use a stand-in runner and never run `pbcopy` | mitigated |
| R-004 | technical | A paste event does not reach a prompt in Terminal.app | low | medium | `ctrl+v` reads the clipboard through the backend | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Bubble Tea v2 delivers `tea.PasteMsg` for a bracketed paste | Cmd+V does nothing and `ctrl+v` is the only route | open |
| A-002 | Cell-motion mouse mode reports motion while the left button stays down | A drag selects nothing | open |
