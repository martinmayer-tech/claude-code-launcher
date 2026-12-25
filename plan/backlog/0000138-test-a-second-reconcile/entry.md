---
title: "Backlog Entry: 0000138 - Test a second reconcile"
summary: "Add a repo instruction that each Reconcile status rule needs a test that reconciles twice."
status: "open"
priority: "low"
theme: "tests"
---
# Backlog Entry: 0000138 - Test a second reconcile

**Source feature:** 0000137-live-sessions-stay-listed

**Source phase:** P2 Implement

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-25

---

## Problem

The first REQ-002 code of feature 0000137 passed a test that ran one reconcile. A second reconcile then returned an older exited row beside the live one. `Reconcile` reads the statuses that the run before stored, so a rule can hold on the first run and fail on the next. The postmortem `plan/postmortems/2026-12-25-second-reconcile-rework-in-req-002.md` records it.

## Suggested Action

Add `ravintio-overrides/instructions/test-a-second-reconcile.md`. It asks each change to a `Reconcile` status rule for a test that reconciles twice and checks that the second run gives the same rows.

## Why Deferred

The confirmed design of feature 0000137 does not list `ravintio-overrides/instructions/`, so `gate-write` refused the file during the run.
