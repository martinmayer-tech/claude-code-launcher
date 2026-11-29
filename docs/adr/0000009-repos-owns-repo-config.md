---
title: "ADR 0000009: The repos component owns the repo config"
summary: "The repos component owns ~/.ccl/repos.json, and the cli component calls it through a Go package API."
status: "superseded"
component: "repos"
version: "0.2.0"
---
# ADR-0000009 - The repos component owns the repo config

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Component:** repos
**File:** `docs/adr/0000009-repos-owns-repo-config.md`
**Date:** 2026-11-23

## Context

`ccl` needs the repo roots and the aliases. Several later steps read the repo list. One component must own the data, so that no other component writes it.

## Decision

The `repos` component owns `~/.ccl/repos.json`. It holds `schemaVersion`, `roots`, and `aliases`. `repos` imports no other component. The `cli` component imports `repos` from its own command file. Later steps call `repos.Resolve` and never read the file.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Keep the config in `cli` | One package | `cli` would own data, and every step that needs a repo would import `cli` | It breaks one owner for each dataset. |
| Store roots in the session registry | One state file | Couples the catalogue to step 3 and its lock | The two steps run at once. |

## Affected Components

| Component | Impact |
|-----------|--------|
| repos | Owns the file and its schema. |
| cli | Calls `repos` from `src/cli/repos.go`. |

## Consequences

**Positive:**
- One component writes and reads the config.
- Steps 5 and 7 depend on a small Go API.

**Negative:**
- The `cli` component gains an import of `repos`.

**Risks:**
- A later step may read the file directly. Review checks the component docs for this.

## Related ADRs

- ADR-0000002 - depends-on

## Supersedes

- none

## Superseded By

- ADR-0000026 - The project list is the only source of folders (0000051-remove-repo-search)
