---
title: "Risk Register - Hub reads the update status file"
summary: "Technical and operational risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Hub reads the update status file

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Version:** 0.12.2
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | The hub prints indented JSON, which reads poorly in the terminal. | high | low | The quirks doc records it. A summary line is deferred. | open |
| R-002 | technical | The status text could hold a token or URL. | low | medium | `lifecycle` scrubs the text before it writes. The hub also cleans and cuts it. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `cli` and `hub` may import `lifecycle` with no import cycle. | The build fails. | open |
