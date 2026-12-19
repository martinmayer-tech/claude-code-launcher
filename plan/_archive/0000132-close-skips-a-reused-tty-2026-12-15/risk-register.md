---
title: "Risk Register - Close skips a reused tty"
summary: "Risks of the window lookup change."
status: "active"
version: "0.1.0"
---
# Risk Register - Close skips a reused tty

**Feature:** 0000132-close-skips-a-reused-tty
**Version:** 0.36.1
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|-------------|------------|--------|------------|--------|
| R-001 | technical | An exited row whose window got a new window id leaves its own window open | low | low | The close still marks the row exited. The user closes the window. | open |
| R-002 | technical | `PruneLaunchers` keeps a launcher that it removed before | low | low | The launcher stays until its window closes. The grace rule is unchanged. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A-001 | The title of a ccl window keeps the `ccl:{name}:` prefix after the session exits | An exited row finds no window and the close only marks the row | open |
