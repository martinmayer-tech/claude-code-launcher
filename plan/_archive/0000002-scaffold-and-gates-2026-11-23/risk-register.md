---
title: "Risk Register - Scaffold and quality gates"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.1.0"
---
# Risk Register - Scaffold and quality gates

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Version:** 0.1.0
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | operational | A new linter release changes its defaults and fails CI. | low | medium | The workflow pins each tool to an exact version. | open |
| R-002 | technical | Coverage falls below 80% as later steps add code. | medium | medium | The gate fails the step that causes the drop, so the step adds tests. | open |
| R-003 | operational | The local Go version differs from the CI version. | medium | low | `setup-go` reads the version from `go.mod`. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | The `macos-latest` runner has `plutil` and `osacompile`. | The CI job fails and the step adds an install line. | open |
| A-002 | `setup-go` can install the Go version that `go.mod` names. | CI fails at setup and the step lowers the version. | open |
