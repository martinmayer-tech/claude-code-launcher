---
title: "Risk Register - Enter brings a live session forward"
summary: "Risks of the focus call and the enter split."
status: "active"
version: "0.1.0"
---
# Risk Register - Enter brings a live session forward

**Feature:** 0000108-enter-brings-a-live-session-forward
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | The window closes between the key press and the call | low | low | The call returns an error and the status line shows it | accepted |
| R-002 | security | A window id from a corrupt registry reaches the script | low | medium | The script takes the id through argv and `checkWindowID` allows digits only | mitigated |
| R-003 | technical | A test runs the real `osascript` | low | medium | Tests use a stand-in runner and the fake | mitigated |
| R-004 | operational | The first `osascript` call shows the macOS automation prompt | low | low | `ccl` already holds the grant for `close` and `list` | accepted |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Setting the window index to 1 and activating Terminal raises a window across Spaces | The order changes and the window may stay off screen | open |
| A-002 | The registry entry holds the Terminal window id of a live session | `Focus` returns an error and the status line shows it | open |
