---
title: "Scope - Hub supervisor stops after failed starts"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Hub supervisor stops after failed starts

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Version:** 0.12.3

## In Scope

- A `stopped` value for `state` in `hub-health.json`, with schema version 1.
- `ccl hub ensure` opens nothing while the state is `stopped`, and it prints the state and the fix.
- `ccl hub start` clears the stopped state and the start history.
- A start that opens a window and then fails closes that window and counts as a start.

## Out of Scope

- A new command that reports hub health.
- A change to the launchd job or its interval.
- A change to the Terminal adapter's output parse.
- Resume by repo name (backlog 0000027).

## Deferred

None.
