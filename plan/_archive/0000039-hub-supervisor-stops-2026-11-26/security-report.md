# Security Report - Hub supervisor stops after failed starts

**Skill:** [validate-and-accept](../skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Version:** 0.12.3

> It is advisory - the review makes no code changes. All findings require human review before action.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** hub, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | availability | hub | `closeStrays` in `src/hub/start.go` closes windows with a `ccl:hub:` title that appeared after the snapshot. A concurrent `ccl hub start` that opened a hub window in that gap could lose it. | None. R-001 stays low. The supervisor holds the lifecycle lock, and a manual start races only inside one Open call. | accepted |
| S-002 | informational | data-exposure | hub | `ClearStopped` and the stopped write in `src/hub/health.go` use the existing temp file and rename, mode 0600. The file holds a fixed fix text and times. No token or URL. | None. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| none added | n/a | none (`govulncheck`: no vulnerabilities found) | n/a | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A forged health file keeps the supervisor stopped | A local process writes the file | hub | low | low | The folder has mode 0700 and the file has mode 0600 | none |

## Recommendations

1. None. The step adds no input path, no dependency, and no write outside the hub's own file.
