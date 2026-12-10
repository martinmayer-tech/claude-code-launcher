---
title: "ADR 0000044: mark sessions that a restart ended by boot time"
summary: "Reconcile flags a live entry that turns exited when its last change is older than the boot."
status: "proposed"
component: "registry"
version: "0.1.0"
---
# ADR-0000044 - Mark sessions that a restart ended by boot time

**Feature:** 0000121-reopen-sessions-after-a-restart
**Component:** registry
**Date:** 2026-12-10

## Context

A crash takes no snapshot. The registry must tell a session that the restart ended from one that ended on its own.

## Decision

`Reconcile` stores `endedAtRestart` when a live entry turns `exited` and its `updatedAt` is older than the boot time. The registry reads the boot time with `sysctl` behind an interface.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| A periodic snapshot | Exact list | Needs a background job | Adds a daemon |
| Compare at read time with no field | No schema change | The first reconcile overwrites `updatedAt` | Loses the fact |

## Affected Components

| Component | Impact |
|-----------|--------|
| registry | A new field and a boot time source |

## Consequences

**Positive:**
- The flag survives later reconciles and later boots.

**Negative:**
- A failed window list on the first reconcile loses the mark.

## Related ADRs

- ADR-0000003 - extends

## Supersedes

- none
