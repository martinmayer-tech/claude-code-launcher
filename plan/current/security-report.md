# Security Report - Remove the hub

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000053-remove-hub
**Version:** 0.17.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** install, registry, lifecycle, sessions, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | data-exposure | install | `removeLegacy` in `src/install/legacy.go` calls `os.RemoveAll` on `{data}/hub`. A symlink at that path is removed, not followed. The path is fixed and holds no user input. | None. | accepted |
| S-002 | low | injection | install | `launchctl bootout` takes `gui/{uid}/com.ccl.hub-supervisor`. The uid is an integer and the label is a constant. | None. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| all modules | go.mod | `govulncheck` reports 0 called vulnerabilities and 1 in a required module that the code does not call | low | accept-risk |

The change adds no dependency.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| The cleanup deletes a file the user needs | A user stored a file at a fixed hub path | install | low | low | NFR-002 limits deletion to four fixed paths and one plist, and a test lists each | none |

## Recommendations

1. None before release.
