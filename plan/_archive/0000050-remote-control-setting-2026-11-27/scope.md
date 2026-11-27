---
title: "Scope - Remote Control as a per-project setting"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Remote Control as a per-project setting

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Version:** 0.14.0

## In Scope

- The `remote-control` file in each project folder. A missing file means off.
- `ccl project set {name} remote-control on` and `off`.
- `ccl open`, `ccl resume`, and `ccl restore` pass `--remote-control` only when the setting is on.
- The `remoteControl` field in each `sessions.json` entry.
- `ccl list` and `ccl project list` show the setting.

## Out of Scope

- Removal of `repos.json` and the root search (step 3 of initiative 0000041).
- The hub session, which keeps its flag until step 5 removes it.
- A TUI (step 4).

## Deferred

Nothing deferred.
