---
title: "Backlog Entry: 0000139 - Parallel tracks commit only their paths"
summary: "Two parallel TDD tracks shared one git index, so one track's commit took the other track's files."
status: "open"
priority: "low"
theme: "pipeline"
---
# Backlog Entry: 0000139 - Parallel tracks commit only their paths

**Source feature:** 0000137-live-sessions-stay-listed

**Source phase:** P2 Implement

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-25

---

## Problem

Feature 0000137 ran two TDD tracks in one working tree. Track B ran `git add` on its own paths and then `git commit`. The index also held the files that track A had staged, so commit `539f16e` took both tracks' changes. Track A then found nothing left to commit. The retrospective `plan/retrospectives/0000137-live-sessions-stay-listed-2026-12-25.md` records it.

## Suggested Action

Ask each parallel unit to commit with a pathspec, as in `git commit -m "{message}" -- {path} {path}`. A pathspec commit takes only the named files, whatever else the index holds. Add the rule to the dispatch template in `ravintio-zero/standards/agent-dispatch-standards.md`, or file it in the pack repo.

## Why Deferred

The run found it during P2, and the pack standard sits outside the confirmed design of feature 0000137.
