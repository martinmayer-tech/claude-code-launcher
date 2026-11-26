---
title: "Scope - Resume by short repo name"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Resume by short repo name

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000035-resume-by-repo-name
**Version:** 0.12.2

## In Scope

- Set `resolveRepo` in `src/cli/resume.go` to the repo resolver that `ccl open` uses.
- Keep the folder path form for an argument that holds a `/` or starts with `~` or `.`.
- Update the `resume` scope and interface docs, and the `cli` docs.

## Out of Scope

- Any change to `repos.Resolve`, the repo config, or `ccl repos`.
- Any change to `ccl open`, `ccl close`, or `ccl list`.

## Deferred

- Nothing deferred.
