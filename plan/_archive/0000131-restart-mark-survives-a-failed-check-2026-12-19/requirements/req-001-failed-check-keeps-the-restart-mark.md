---
title: "Requirement: REQ-001 - Failed check keeps the restart mark"
summary: "A failed reconcile never costs a session its restart mark."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Failed check keeps the restart mark

**Feature:** 0000131-restart-mark-survives-a-failed-check
**Source:** US-001
**Priority:** must-have

## User Story

As a developer, I reboot with sessions open, so that each ended session carries the restart mark even if the first check failed.

## Functional Requirements
- When a reconcile changes a live entry to `unknown`, `Reconcile` keeps the old `updatedAt`.
- When a reconcile changes an `unknown` entry to `exited`, `Reconcile` sets `endedAtRestart` when `updatedAt` is before the boot.
- When a reconcile cannot judge an `exited` entry, `Reconcile` leaves the entry as it is.
- When a reconcile changes an `unknown` entry to a live status or `window-lost`, `Reconcile` clears `endedAtRestart`, as before.

## Acceptance Criteria
- [ ] AC-1: failed first check
  - Given a live entry from before the boot and a first reconcile whose window list fails
  - When a later reconcile finds the session exited
  - Then `endedAtRestart` is true
- [ ] AC-2: old exited row
  - Given an exited entry from before the boot with `endedAtRestart` false and a reconcile whose window list fails
  - When a later reconcile finds the session exited
  - Then the entry stays `exited` and `endedAtRestart` stays false
- [ ] AC-3: live row
  - Given a live entry and a reconcile whose window list fails
  - When the reconcile ends
  - Then the entry reads `unknown` and `updatedAt` has not changed

## Dependencies
- none
