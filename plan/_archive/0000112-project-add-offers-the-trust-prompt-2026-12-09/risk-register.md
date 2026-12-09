---
title: "Risk Register - Project add offers the trust prompt"
summary: "Risks of the trust offer and the wait."
status: "active"
version: "0.1.0"
---
# Risk Register - Project add offers the trust prompt

**Feature:** 0000112-project-add-offers-the-trust-prompt
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | The human closes the window before accepting the prompt | medium | low | The wait ends after 2 minutes and the add fails with the folder named | accepted |
| R-002 | technical | Claude Code changes where it stores the trust flag | low | medium | `CheckTrusted` fails closed, so the add fails and names the file and the key | accepted |
| R-003 | security | The folder path reaches a shell or script line | low | high | The path passes as the working folder through the launcher, which the `terminal` component already guards | mitigated |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | Claude Code writes the trust flag when the human accepts the prompt | The wait times out | open |
| A-002 | `claude` is on the path of the launcher script | The window shows an error and the wait times out | open |
