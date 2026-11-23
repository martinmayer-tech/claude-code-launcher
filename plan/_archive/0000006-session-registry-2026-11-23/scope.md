---
title: "Scope - Session registry"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.2.0"
---
# Scope - Session registry

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Version:** 0.2.0

## In Scope

- The `registry` component with `component.yml`, a data contract, and `docs/`.
- `sessions.json` at schema version 1, with folder mode `0700` and file mode `0600`.
- Writes through an `O_EXCL` temp file, `fsync`, and `rename`, under an `flock` lock.
- Reconciliation against injected window and process listers.
- The statuses `running`, `window-lost`, `exited`, and `unknown`.
- The Go API: `Open`, `List`, `Add`, `Update`, `Remove`, and `Reconcile`.

## Out of Scope

- Every `ccl` command that opens, lists, or closes a session.
- The real Terminal window lister. Step 2 builds the adapter.
- Setting the hub flag from a command. Step 10 does that.

## Deferred

- Nothing deferred.
