---
title: "Backlog Entry: 0000057 - gate-write blocks the first sentinel write and cd paths"
summary: "The gate-write hook blocks a Bash command that writes the sentinel, and it reads a relative path after cd as outside the design."
status: "parked"
priority: "low"
theme: "pipeline"
---
# Backlog Entry: 0000057 - gate-write blocks the first sentinel write and cd paths

**Source feature:** 0000049-project-config

**Source phase:** P0

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-27

---

## Problem

Step 1 of initiative 0000041 hit two `gate-write` blocks. First, a Bash command that wrote `plan/.orchestrator-active` and a plan artifact together failed with "No orchestrator sentinel". The sentinel had to exist before the command ran. Second, a command that ran `cd plan/current && cat > story-map.md` failed because the design's component paths did not list `story-map.md`. The hook read the path without the `cd`. Each block cost one retry.

## Suggested Action

Name both cases in the orchestrator's P0 start actions. Write the sentinel with its own tool call first, and write each artifact with its full path from the repo root. A later change could make the hook resolve a path after `cd`.

## Why Deferred

The fix edits a pack hook and a pack skill. A step that builds a feature must not edit pack files. Source: retrospective `plan/retrospectives/0000049-project-config-2026-11-27.md`.

## Moved

The problem sits in the RAVINTIO Zero pack, so RAVINTIO Zero entry 0000649 tracks it. Delivery of initiative 0000041 parked this entry on 2026-11-28.
