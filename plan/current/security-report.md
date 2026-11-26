# Security Report - Resume by short repo name

**Skill:** [validate-and-accept](../skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000035-resume-by-repo-name
**Version:** 0.12.2

> It is advisory - the review makes no code changes. All findings require human review before action.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** cli
**Review Scope:** code review

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | cli | `src/cli/resume.go` passes the repo argument to `repos.Resolve`, which rejects any name outside its name rule before it matches. A name never reaches a shell or a path join. | none | accepted |
| S-002 | informational | config | cli | The path form still goes through `repoFromPath`, which follows symbolic links and requires a folder. The result is unchanged from before. | none | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| none added | n/a | none | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A crafted name resolves to an unintended folder | Argument with `..` or `/` | cli | low | low | An argument with `/` or a leading `.` takes the path form. Any other name must match the name rule and a scanned repo. | none |

## Recommendations

1. No action. The step adds no critical or high finding.
