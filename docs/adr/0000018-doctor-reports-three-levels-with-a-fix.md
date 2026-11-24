---
title: "ADR 0000018: The doctor reports three levels with a fix"
summary: "Each doctor check reports ok, warn, or fail, and a fix when it is not ok. Only a fail makes the doctor exit 1."
status: "proposed"
component: "cli"
version: "0.12.0"
---
# ADR-0000018 - The doctor reports three levels with a fix

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Component:** cli
**File:** `docs/adr/0000018-doctor-reports-three-levels-with-a-fix.md`
**Date:** 2026-11-24

## Context

The doctor had one check that returned pass or fail. Some findings, such as a missing `caffeinate`, hurt less than others, such as a failed login. The human also needs the repair step next to each finding.

## Decision

A check keeps its signature `Run() (detail string, err error)`. An error of type `*CheckError` carries a level of `warn` or `fail` and a fix. Any other error is `fail` with no fix.

`--json` reports `name`, `status`, `detail`, and `fix` for each check, and keeps the `ok` field, which is false only for `fail`. The doctor exits 1 only when a check fails.

Two checks read text that no source documents. The Remote Control check reads `claude --help` for `remote-control`. The window-restore check reads `NSQuitAlwaysKeepsWindows` from the Terminal domain. Each reports `warn` and never `fail` when it cannot decide.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Change `Run` to return a result struct | Clear | It edits every existing check and test | The error type keeps the old checks as they are. |
| Pass or fail only | No change | A minor finding fails the doctor | The entry asks for `warn`. |
| Put the fix in the detail text | No new field | Scripts cannot read it | `--json` needs a field. |

## Affected Components

| Component | Impact |
|-----------|--------|
| cli | Adds `CheckError`, the levels, and the new checks. |

## Consequences

**Positive:**
- A script reads each level and fix from `--json`.
- Existing checks and tests keep working.

**Negative:**
- Two checks rest on undocumented behaviour, so they may warn for no reason.

**Risks:**
- A new macOS release may change `NSQuitAlwaysKeepsWindows`. The check warns, so no one is blocked.

## Related ADRs

- ADR-0000002 - related-to

## Supersedes

- none

## Superseded By

- none
