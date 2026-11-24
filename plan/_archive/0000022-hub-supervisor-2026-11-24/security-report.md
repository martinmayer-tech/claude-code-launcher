# Security Report - Hub supervisor

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Version:** 0.11.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** hub, lifecycle, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | file-permissions | hub | `src/hub/health.go` writes `hub-health.json` through a temp file, `chmod 0600`, and a rename in a `0700` folder. | None. | mitigated |
| S-002 | low | file-permissions | hub | `src/hub/agent.go` writes the plist with mode `0600` and creates the LaunchAgents folder with mode `0755`, which is the shared system mode. The log folder has mode `0700`. | None. | mitigated |
| S-003 | informational | injection | hub | `render` in `src/hub/agent.go` escapes every value as XML. A test pins the escape of `&`, `<`, and `>`. The plist values come from `os.Executable`, `os.UserHomeDir`, and a constant `PATH`. | None. | mitigated |
| S-004 | informational | path-traversal | hub | `Install` rejects a relative executable, agent folder, or log path before any write. No path comes from the command line. | None. | mitigated |
| S-005 | informational | data-exposure | hub | `hub-health.json` and the plist hold times, a state word, and paths. They hold no token and no Remote Control URL. A test checks for `http`. | None. | mitigated |
| S-006 | low | denial-of-service | hub | The agent runs each minute. A broken hub opens at most three windows in ten minutes, then `Ensure` returns `ErrUnhealthy`. | None. | mitigated |
| S-007 | informational | injection | hub | `readHealth` caps the file at 64 KiB and ignores a file with another schema version. A hand-edited file cannot start more than the cap allows. | None. | mitigated |
| S-008 | low | access-control | hub | The supervisor reopens a hub that the human closed on purpose. | The human runs `ccl hub agent remove`. | accepted |
| S-009 | informational | concurrency | lifecycle | `TakeLock` reuses the existing `O_EXCL` lock and its stale-pid takeover. A reused pid keeps a stale lock until that pid ends, as the existing quirk states. | None. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none | low | accept-risk |

The module holds no third-party dependency, and `go.mod` holds no `require` line. `govulncheck` runs in CI.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| The supervisor races an update job | Both open the hub together | hub, lifecycle | low | medium | Both take `job.lock`, and `Ensure` skips an open job. | none |
| A planted plist runs another program | A write to `~/Library/LaunchAgents` by another process | hub | low | high | The same user owns the folder, and `Install` rewrites the file with mode `0600`. | A process that runs as the user can already do this. |
| A corrupt health file starts windows without end | A bad `starts` list | hub | low | low | An unreadable file counts as empty, and the fourth start in ten minutes never happens. | none |

## Recommendations

1. None before release. The human checks the real launchd run.

Risk register cross-check: tests and code mitigate R-001, R-003, R-004, R-006, and R-007. The register accepts R-002 and R-005.
