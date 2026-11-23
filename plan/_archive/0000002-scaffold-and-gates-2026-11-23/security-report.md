# Security Report - Scaffold and quality gates

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Version:** 0.1.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | cli | `src/cli/cli.go` echoes the user's command name in the unknown-command error. It goes to stderr and through `%q`, so control characters stay escaped. | none | accepted |
| S-002 | informational | config | cli | `.github/workflows/go.yml` installs three tools with `go install` at pinned versions. `permissions` is `contents: read` and `persist-credentials` is false. | Pin tool checksums if a later step needs a stricter supply chain. | accepted |
| S-003 | informational | config | cli | `scripts/file-gates.sh` passes found file paths to `plutil` and `osacompile` as quoted arguments, never through a shell. | none | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library (go1.27.4) | 1.27.4 | none. `govulncheck ./...` reports no vulnerability. | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A hostile argument alters behaviour | Command-line arguments | cli | low | low | The registry looks up exact names only and runs no shell. | none |
| A compromised dev tool in CI | `go install` at a pinned tag | cli | low | medium | Exact version pins and a read-only token. | No checksum pin. |

## Recommendations

1. No action before release. The component reads no input beyond its arguments and stores no data.

## Risk register cross-check

- R-001: mitigated by exact tool pins in `go.yml`.
- R-002: mitigated by the coverage gate.
- R-003: mitigated by `go-version-file: go.mod`.
