---
title: "Postmortem: 2026-12-25 - Second reconcile rework in REQ-002"
summary: "The first REQ-002 code returned an older exited row on the second reconcile, beside the row that the first reconcile returned."
status: "open"
---
# Postmortem: 2026-12-25 - Second reconcile rework in REQ-002

> Path: `plan/postmortems/2026-12-25-second-reconcile-rework-in-req-002.md`. Written by `ravintio-postmortem`.
> Blameless: a cause names a gap in a process, check, standard, or tool. Never name a person or an agent.
> Copy no credential from a log. Name the file and the line instead.

**Trigger:** P2 self-correction (REQ-002)
**Feature:** 0000137
**Date:** 2026-12-25

## Summary

The first REQ-002 code picked one row among the exited rows only. On the next reconcile, the returned row read `running`, so the older row became the only exited candidate and returned too. A review in P2 found it, and the fault never shipped.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-25T09:24:59Z | The REQ-002 unit finishes with tests that pass. | `plan/current/build-log.md`, `Done: U2 REQ-002` |
| 2026-12-25T09:26:07Z | A review of the diff finds that a second reconcile returns the older row. The run logs a rework. | `plan/current/build-log.md`, `Rework: REQ-002` |
| 2026-12-25T09:26:07Z | A new test that reconciles twice fails. | `plan/current/build-log.md`, `RED: U2 REQ-002 rework` |
| 2026-12-25T09:26:43Z | A fix lets a live row keep the id, and the test passes. | commit `2ffd535` |

First missed chance to catch it: the REQ-002 test-writer unit. Its two-row test ran one reconcile only.

## 5 whys

1. A second reconcile returned an older exited row beside the live one.
2. `returnOnlyLatest` compared exited rows only, and ignored a row that was already live with the same id.
3. The tests checked the state after one reconcile, so the second run never happened.
4. The requirement named the end state after one reconcile and said nothing about the next run.
5. The repo had no instruction that a status rule in `Reconcile` must hold on a second run, which reads the first run's output.

**Gap:** no repo instruction asks for a second reconcile in tests of a `Reconcile` status rule.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | A live row keeps the id, and only the latest exited row returns. A test reconciles twice in both name orders. | done | feature 0000137 | `src/registry/reconcile.go`, `src/registry/reconcile_test.go` | `go test ./src/registry/` | `2ffd535` |
| preventive | Add a repo instruction to test a second reconcile for each status rule change. | filed | the human | `ravintio-overrides/instructions/test-a-second-reconcile.md` | P0 reads the instruction into each design | 0000138 |
| detective | none, because a diff review in P2 found the fault before validation. | none | none | none | none | none |
