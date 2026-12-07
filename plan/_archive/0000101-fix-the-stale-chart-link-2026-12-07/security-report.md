# Security Report - Fix the stale chart link in the projects proposal

**Feature:** 0000101-fix-the-stale-chart-link

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** projects
**Review Scope:** code review

## Findings

No findings. The change edits one path in `src/projects/docs/migrations/proposed-projects-root-setting.md:18` and the version in `src/projects/component.yml`.

## Dependency Audit

The change adds no package. `govulncheck` reports no vulnerability.

## Threat Model

No new threat. The change adds no input, code, or network surface.

## Recommendations

1. None.
