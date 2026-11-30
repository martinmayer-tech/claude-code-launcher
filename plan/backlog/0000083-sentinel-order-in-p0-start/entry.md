---
title: "Backlog Entry: 0000083 - P0 start writes the sentinel before any other plan file"
summary: "The gate-write hook blocks a plan write until the sentinel exists. P0 start lists the sentinel after the build log."
status: "open"
priority: "low"
theme: "pipeline"
---
# Backlog Entry: 0000083 - P0 start writes the sentinel before any other plan file

**Source feature:** 0000078-tui-project-actions

**Source phase:** P0

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-30

---

## Problem

Discovery Start Actions in `.claude/skills/ravintio-orchestrator/references/orchestrator-p0-start-actions.md` writes the sentinel at step 4 and the build log at step 5. A step that writes both in one command hits the gate-write hook, which blocks the whole command because the sentinel does not exist yet. Step 2 of initiative 0000076 lost one command to it. The retrospective is `plan/retrospectives/0000078-tui-project-actions-2026-11-30.md`.

## Suggested Action

1. Say in step 4 that the sentinel, `plan/.feature-id`, `plan/.run-mode`, and `plan/.run-speed` each need their own write, before any file under `plan/current/`.
2. Say that a step uses the Write tool for them, because a compound shell command fails as a whole.

## Why Deferred

The loss is one command. A change to the orchestrator reference needs its own step.
