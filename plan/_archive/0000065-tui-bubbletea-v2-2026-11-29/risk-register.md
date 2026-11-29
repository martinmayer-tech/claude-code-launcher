---
title: "Risk Register - TUI on Bubble Tea v2 with no start-up delay"
summary: "Technical risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - TUI on Bubble Tea v2 with no start-up delay

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Version:** 0.20.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | v2 changes the layout of a TUI state | medium | low | Images before and after compare each state. | open |
| R-002 | technical | The v2 API breaks a model test | medium | low | Port the test and keep each assertion. | open |
| R-003 | operational | The fallback binary `ccl-tui` needs signing | low | medium | `ccl install` places and signs it, and a test covers the path. | open |
| R-004 | security | Three new modules widen the supply chain | low | medium | `govulncheck` runs in CI, and the licence file lists each module. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | The `charm.land` modules resolve through the Go module proxy | The step stops with a `Blocked:` line | open |
| A-002 | v2 does not query the terminal in package `init` | The fallback binary applies | open |
