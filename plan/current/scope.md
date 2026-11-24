---
title: "Scope - Open a session with Remote Control"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.6.0"
---
# Scope - Open a session with Remote Control

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000010-open-session
**Version:** 0.6.0

## In Scope

- The `sessions` component with its manifest and docs.
- `ccl open {repo} [--name {n}]` with `--json`.
- A repo argument that is a short name or a folder path.
- The check that the folder exists and holds `.git`.
- The default name, the numbered suffix, and the name rule.
- A registry entry with status `running`.
- A report that the session awaits folder trust.

## Out of Scope

- Listing and closing sessions. Step 6 owns them.
- A short name in `ccl resume`. Backlog entry 0000027 holds it.
- A watch of the window after it opens.
- Reading the folder-trust state.
- The hub flag. Step 10 owns it.

## Deferred

Nothing deferred.
