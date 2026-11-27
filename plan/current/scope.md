---
title: "Scope - Remove repos.json and the root search"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Remove repos.json and the root search

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Version:** 0.15.0

## In Scope

- `ccl open` and `ccl resume` accept a project name and nothing else.
- Removal of `ccl repos`, the `repos` component, `CCL_ROOTS`, the `roots` and `aliases` fields, and the `~/d` default.
- A `ccl doctor` warning for an old `~/.ccl/repos.json`.
- A guard test that keeps `.ccl` out of the shipped code.
- Updates to the docs, `product.yml`, and the cli tests.

## Out of Scope

- Deleting a user's old `~/.ccl/repos.json`. Nothing deletes it.
- A TUI (step 4 of initiative 0000041).
- The hub session and its removal (step 5).
- A migration or alias for old short names. Nobody uses `ccl` yet.

## Deferred

Nothing deferred.
