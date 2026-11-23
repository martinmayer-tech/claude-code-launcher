---
title: "ADR 0000003: The registry component owns sessions.json"
summary: "One component owns the session file, and every other component reads and writes through its API."
status: "accepted"
component: "registry"
version: "0.2.0"
---
# ADR-0000003 - The registry component owns sessions.json

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Component:** registry
**File:** `docs/adr/0000003-registry-owns-sessions-file.md`
**Date:** 2026-11-23

## Context

Steps 5 to 12 read and write session records. Each of them could open the file on its own. Two writers with different rules would corrupt it. Hard Limit 5 requires one owner for each dataset.

## Decision

The `registry` component owns `~/Library/Application Support/ccl/sessions.json`. Every other component calls the registry API. No other package opens the file.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Each command reads and writes the file | No shared package | Every command repeats the lock and the write rules | It breaks data ownership and invites lost entries. |
| A background daemon owns the file | One writer by design | Adds a process to start, monitor, and restart | The tool is short-lived and needs no daemon. |

## Affected Components

| Component | Impact |
|-----------|--------|
| registry | Owns the data and the API. |
| cli | Later command files call the registry API. |

## Consequences

**Positive:**
- One place enforces the lock, the modes, and the schema check.
- A schema change needs one migration proposal.

**Negative:**
- Every session command depends on the `registry` package.

**Risks:**
- A command that opens the file directly bypasses the lock. Code review and the data contract forbid it.

## Related ADRs

- ADR-0000001 - related-to
- ADR-0000004 - related-to

## Supersedes

- none

## Superseded By

- none
