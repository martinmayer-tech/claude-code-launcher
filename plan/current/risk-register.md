---
title: "Risk Register - Coverage gate refuses a terminal"
summary: "Risks of the terminal check."
status: "active"
version: "0.1.0"
---
# Risk Register - Coverage gate refuses a terminal

**Feature:** 0000123-coverage-gate-refuses-a-terminal
**Version:** 0.32.2
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|-------------|------------|--------|------------|--------|
| R-001 | technical | `/usr/bin/script` takes other flags on Linux than on macOS | low | low | The test skips outside macOS, and CI runs on macOS | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A-001 | `script` gives the child a terminal on the CI runner | The test needs another route to a terminal | open |
