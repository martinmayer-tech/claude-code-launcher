# Security Report - Session registry

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000006-session-registry
**Version:** 0.2.0

> It is advisory. The review makes no code changes. The agent fixed S-001 during P3 before this report.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** registry
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | injection | registry | `src/registry/reconcile.go` passes the entry's `tty` to `ps -t`. A value that starts with `-` could act as a `ps` flag. The file is `0600` and the user's own, and no shell runs. | Reject an empty tty and a tty that starts with `-`. | mitigated. `TestReq003PsListerRejectsFlagLikeTTY` covers it. |
| S-002 | informational | data exposure | registry | `sessions.json` holds repo paths and session ids. | Keep folder `0700` and file `0600`. Tests check both. | mitigated |
| S-003 | informational | path traversal | registry | `Open(dir)` joins fixed file names to a caller-supplied folder. No entry field forms a path. | none | accepted |
| S-004 | informational | availability | registry | A process that holds the lock and never exits blocks other writers. The OS drops the lock at process exit. | none | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library (go1.27.4) | 1.27.4 | none. `govulncheck ./...` reports no vulnerability. | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| Another local user reads or edits the file | A shared Mac | registry | low | medium | Folder `0700`, file `0600`, `O_EXCL` temp file at `0600`. | none |
| A crash corrupts the file | Power loss mid-write | registry | low | high | Temp file, `fsync`, `rename`. | none |
| A newer file is overwritten by an older ccl | Version skew | registry | low | high | An unknown `schemaVersion` fails and writes nothing. | none |

## Recommendations

1. No action before release.

## Risk register cross-check

- R-001: mitigated by the `flock` lock and the 20-writer test.
- R-002: mitigated by the temp file and the fault-injection test.
- R-003: mitigated by tty-first matching. A title-only match remains the last fallback.
- R-004: mitigated by the mode tests.
- R-005: mitigated by the schema check.
