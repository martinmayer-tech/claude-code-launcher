---
title: "Security Report - Reopen sessions after a restart"
summary: "Security review of the restart mark and the reopen."
---
# Security Report - Reopen sessions after a restart

**Feature:** 0000121-reopen-sessions-after-a-restart

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** registry, resume, lifecycle, cli, tui
**Review Scope:** code review and dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | medium | dependency | cli, install | `govulncheck` reports GO-2026-7038 in `encoding/json` of go1.27.4. The base commit has it too. `ccl` decodes only local files. | Set the `go` line of `go.mod` to 1.27.5 | open |
| S-002 | low | injection | registry | `src/registry/boot.go` runs `sysctl` with fixed arguments and a timeout. No caller value reaches it. | none | mitigated |
| S-003 | low | injection | cli | `src/cli/restart.go` passes the entry name and id from `sessions.json` to the launcher. `resume` checks the id pattern, and the launcher quotes each value. The file has mode 0600. | none | mitigated |

## Recommendations

1. Raise the Go version to 1.27.5 in its own change.
