---
title: "ADR 0000004: Write sessions.json through a temp file under an flock lock"
summary: "Each change locks a separate lock file, writes a temp file, and renames it over the session file."
status: "proposed"
component: "registry"
version: "0.2.0"
---
# ADR-0000004 - Write sessions.json through a temp file under an flock lock

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Component:** registry
**File:** `docs/adr/0000004-atomic-write-under-flock.md`
**Date:** 2026-11-23

## Context

Several `ccl` processes can run at once. A hub session and an operator can each add a session. A crash or power loss can stop a write half way. The registry must lose no entry and must never leave a partial file.

## Decision

Each change takes an exclusive `flock` lock on `sessions.lock`. It then reads `sessions.json`, edits the entries, and writes a temp file in the same folder. The temp file opens with `O_EXCL` and mode `0600`. The registry calls `fsync`, renames the temp file over `sessions.json`, and syncs the folder. The lock lives in a separate file because a rename replaces the inode of `sessions.json`.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Write the file in place | Fewer calls | A crash leaves a partial file | It risks corruption. |
| Lock `sessions.json` itself | One file | The rename drops the lock on the old inode | Two writers could both hold a lock. |
| A SQLite database | Built-in transactions | Needs a third-party module | ADR-0000001 bans modules. |

## Affected Components

| Component | Impact |
|-----------|--------|
| registry | Sets how it writes every change. |

## Consequences

**Positive:**
- A crash keeps the old file whole.
- Writers on one folder never lose an entry.

**Negative:**
- Every change reads and rewrites the whole file.
- `flock` ties the registry to Unix systems. The tool targets macOS only.

**Risks:**
- A holder that never releases the lock blocks others. The OS drops the lock when the process ends.

## Related ADRs

- ADR-0000001 - related-to
- ADR-0000003 - related-to

## Supersedes

- none

## Superseded By

- none
