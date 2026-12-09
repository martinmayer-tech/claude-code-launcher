---
title: "Risk Register - Waiting sessions stand out"
summary: "Risks of the waiting marker and the notification."
status: "active"
version: "0.1.0"
---
# Risk Register - Waiting sessions stand out

**Feature:** 0000109-waiting-sessions-stand-out
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | security | A session or project name reaches the AppleScript source | low | medium | The script is fixed and the names pass through argv only | mitigated |
| R-002 | technical | A test runs the real `osascript` | low | medium | Tests swap the runner | mitigated |
| R-003 | operational | Many sessions change at once and send many notifications | low | low | The human turns the setting off with `ccl notify off` | accepted |
| R-004 | technical | A text that starts with a dash reads as an `osascript` option | low | low | The call passes `--` before the arguments, so the option list ends | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `osascript -e` with `on run argv` receives trailing arguments as argv | The notification text is empty | open |
| A-002 | macOS shows a notification from `osascript` once the human allows it | The call succeeds and nothing shows | open |
