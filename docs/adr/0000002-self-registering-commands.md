---
title: "ADR 0000002: Register commands and checks from init functions"
summary: "Each command and doctor check registers itself from its own file, so steps add a file and edit no shared list."
status: "proposed"
component: "cli"
version: "0.1.0"
---
# ADR-0000002 - Register commands and checks from init functions

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Component:** cli
**File:** `docs/adr/0000002-self-registering-commands.md`
**Date:** 2026-11-22

## Context

Eleven later steps add commands and doctor checks. Several run at once. A shared list of commands would conflict on every merge.

## Decision

Each command file calls `Register` from its `init` function. Each check file calls `RegisterCheck` the same way. The registries live in package `cli`. They panic on an empty or duplicate name, so a clash fails at start-up and in every test.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| One `switch` in `main` | Explicit | Every step edits the same lines | It forces merge conflicts. |
| Code generation | No `init` use | Adds a build step and a generated file | It adds a shared file. |

## Affected Components

| Component | Impact |
|-----------|--------|
| cli | Sets how every later step adds a command or check. |

## Consequences

**Positive:**
- Two steps never edit one shared list.
- A duplicate name fails the test run.

**Negative:**
- Registration order depends on file names, so the registry sorts its output.

**Risks:**
- A command file outside package `cli` never registers. Later steps keep their command files in `src/cli/`.

## Related ADRs

- ADR-0000001 - related-to

## Supersedes

- none

## Superseded By

- none
