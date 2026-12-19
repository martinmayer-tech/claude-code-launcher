---
title: "Risk Register - Restart mark survives a failed check"
summary: "Risks of the reconcile change."
status: "active"
version: "0.1.0"
---
# Risk Register - Restart mark survives a failed check

**Feature:** 0000131-restart-mark-survives-a-failed-check
**Version:** 0.36.4
**Overall Risk Level:** low

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|-------------|------------|--------|------------|--------|
| R-001 | technical | An entry that reads `unknown` for a reason other than a boot gains the mark when it exits | low | low | The mark needs an `updatedAt` before the boot, so only a row idle since before the boot gains it | open |
| R-002 | technical | An exited row that a failed check no longer touches hides a revived session until the next good check | low | low | Only a new launch revives a row, and the launch writes the status itself | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|------------|-----------------|--------|
| A-001 | A session whose check failed after a boot was live before it | A row that never ran gains the mark and `ccl restart` reopens it | open |
