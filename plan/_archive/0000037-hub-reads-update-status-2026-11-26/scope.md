---
title: "Scope - Hub reads the update status file"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Hub reads the update status file

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Version:** 0.12.2

## In Scope

- Export `StatusPath` from `lifecycle` and use one constant for the file name.
- Call `StatusPath` from `src/cli/hub.go`.
- Use the real name in `src/cli/hub_test.go` and `src/hub/start_test.go`.
- Change the hub docs and manifest text that name `update-status.json`.

## Out of Scope

- A change to the status file schema.
- A readable summary of the status text. The hub prints the cleaned text.
- Resume by repo name (backlog 0000027) and the supervisor stop (backlog 0000040).

## Deferred

- A readable summary line in place of the raw JSON. It blocks nothing.
