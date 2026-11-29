---
title: "Backlog Entry: 0000056 - Run the linters before each P2 commit"
summary: "The implement skill runs lint only at the end of P2, so a lint finding reaches a commit and needs a fix commit."
status: "parked"
priority: "low"
theme: "pipeline"
---
# Backlog Entry: 0000056 - Run the linters before each P2 commit

**Source feature:** 0000049-project-config

**Source phase:** P2

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-27

---

## Problem

The implement skill names the affected tests for each cycle and the full suite once. It never names the linters for a Go repo. In step 1 of initiative 0000041, `golangci-lint` found two issues after the code commit (`src/projects/trust.go` and `src/projects/trust_test.go`). The fix needed its own commit `d4103ea`.

## Suggested Action

Add the repo's lint and format commands from the stack declaration to the per-cycle checks of `ravintio-implement`. Run them before the commit of each unit.

## Why Deferred

The change edits a pack skill. A step that builds a feature must not edit pack files.

## Moved

The problem sits in the RAVINTIO Zero pack, so RAVINTIO Zero entry 0000668 tracks it. Chart of the next initiative parked this entry on 2026-11-29.
