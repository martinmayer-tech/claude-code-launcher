# Security Report - Open a session with Remote Control

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000010-open-session
**Version:** 0.6.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** sessions, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | sessions | `validName` in `src/sessions/open.go` limits a name to `^[A-Za-z0-9._-]+$` and 64 characters before it reaches the argv or the window title. The terminal adapter also quotes each argument. | None. | mitigated |
| S-002 | informational | injection | cli | A repo argument that is a short name goes through `repos.Resolve`, which never joins the name to a path. A path argument is the user's own input. | None. | mitigated |
| S-003 | low | data-exposure | sessions | The folder-trust prompt is not read. A session can wait on it with Remote Control already on, and the phone user can see it. | The output tells the user to answer the prompt in the window. | accepted |
| S-004 | informational | data-exposure | cli | An ambiguous-name error prints each candidate path to stderr. The paths belong to the local user. | None. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none | low | accept-risk |

The module holds no third-party dependency.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A name runs as shell code | `--name '$(x)'` | sessions | low | high | The name rule and the launcher quoting. Tests cover `a/b`, `a b`, and `a:b`. | none |
| A session opens in a non-repo folder | A path with no `.git` | sessions | low | medium | `checkRepo` refuses it before any window opens. | none |
| A short name opens the wrong repo | A prefix that matches two repos | cli | medium | medium | `repos.Resolve` fails on an ambiguous prefix. | none |

## Recommendations

1. None before release.

Risk register cross-check: tests and code mitigate R-001, R-002, and R-003. The register accepts R-004. The human run covers R-005.
