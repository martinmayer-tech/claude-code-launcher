# Security Report - Snapshot, close all, and restore

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000016-snapshot-restore
**Version:** 0.8.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** lifecycle, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | integrity | lifecycle | `job.json` holds repo paths and session ids that `Job.reopen` in `src/lifecycle/job.go` passes to `resume`. Another local process that can write the file could name a folder to open. The file has mode `0600` in a folder of mode `0700`, and `resume` checks the id pattern. | Accept. Only the local user can write the file. | accepted |
| S-002 | low | integrity | lifecycle | `store.lock` in `src/lifecycle/lock.go` treats a pid as live when `kill(pid, 0)` succeeds. A reused pid keeps a stale lock. The error names the pid and the start time. | Accept. The user deletes `job.lock` when the process is gone. | accepted |
| S-003 | informational | integrity | lifecycle | `store.save` in `src/lifecycle/state.go` writes through a temp file, an `fsync`, and a rename. A fault test pins that a failed write leaves the old file and no temp file. | None. | mitigated |
| S-004 | informational | path-traversal | lifecycle | The job builds only two paths, `job.json` and `job.lock`, from the registry folder. No argument or job field reaches a path. | None. | mitigated |
| S-005 | informational | data-exposure | cli | `ccl snapshot` and `ccl restore` print session names, states, and error text to stdout. They belong to the local user. | None. | accepted |
| S-006 | informational | integrity | lifecycle | `defaultAlive` in `src/lifecycle/job.go` refuses a pid of 0 or less, so `kill(0, 0)` never probes a process group. | None. | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none | low | accept-risk |

The module holds no third-party dependency. This machine has no `govulncheck`, and CI runs it.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A restore opens a session twice | A stop between the reopen and its record | lifecycle | low | medium | `Resume` refuses with `ErrSessionOpen`, and the job records `reopened`. A fault test stops the job at every point. | none |
| Two jobs close or open the same session | Two shells run `ccl restore` | lifecycle | low | high | The lock refuses a second job while its holder runs. | none |
| A hostile job file reaches `resume` | A local process rewrites `job.json` | lifecycle | low | medium | File mode `0600` in a folder of mode `0700`, and the id pattern check in `resume`. | none |

## Recommendations

1. None before release.

Risk register cross-check: tests and code mitigate R-001, R-002, R-003, and R-006. The register accepts R-004 and R-005. The human run covers A-001 and A-002.
