---
title: "Risk Register - Terminal adapter works on real Terminal"
summary: "Technical and operational risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Terminal adapter works on real Terminal

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Version:** 0.12.1
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | The bulk read returns fewer titles than ids, so a window gets the wrong title. | medium | medium | Read ids and ttys in bulk, then titles in one call. Skip a window that closes mid-read. | open |
| R-002 | operational | Keeping the launcher leaves files in the private folder after a failure. | medium | low | `Close` removes the launcher by the title uuid. Each file has mode 0700. | open |
| R-003 | technical | The step session lacks the Automation grant, so the real-Terminal suite can't run. | high | medium | The chart records the suite as human-verified in that case. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | `character id 9` returns a tab inside the `tell` block. | The parser still rejects the output and the real-Terminal suite fails. | open |
