# Security Report - Hub reads the update status file

**Skill:** [validate-and-accept](../skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Version:** 0.12.2

> It is advisory - the review makes no code changes. All findings require human review before action.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** lifecycle, cli, hub
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | data-exposure | hub | `src/hub/start.go` prints the status text with control characters removed and a 4096-byte cap. The text is the status JSON, which `lifecycle` already scrubs of URLs and tokens (`src/lifecycle/status.go`). | None. R-002 stays mitigated by two layers. | accepted |
| S-002 | informational | config | lifecycle | `StatusPath` joins a fixed file name to a folder that the caller passes. It reads no user input. | None. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| none added | n/a | none | n/a | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A token reaches the terminal through the status text | A brew output line holds a secret | hub | low | medium | `scrub` in `lifecycle`, control-character cleaning and a cap in `hub` | none |

## Recommendations

1. None. The step adds no input path, no dependency, and no write.
