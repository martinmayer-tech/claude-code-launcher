---
title: "Risk Register - Live sessions stay listed"
summary: "Risks of the test isolation and the exited row fix."
status: "active"
version: "0.1.0"
---
# Risk Register - Live sessions stay listed

**Feature:** 0000137-live-sessions-stay-listed
**Version:** 0.36.6
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|-------------|------------|--------|------------|--------|
| R-001 | technical | Two exited rows hold one id, and the wrong row returns | low | low | The row with the latest `updatedAt` returns, and the other stays `exited` | open |
| R-002 | technical | A test package other than `cli` writes to the real home folder | low | medium | AC-1 of REQ-001 checks a checksum across the whole `go test ./...` run | open |
| R-003 | technical | A test that needs the real `HOME` breaks under the temporary one | low | low | The full suite runs in P2 and P3 | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A-001 | A temporary `HOME` moves the ccl data folder on macOS | The guard fails the package | open |
| A-002 | A resumed session keeps its pid and tty | The row stays `exited`, as it does now | open |
