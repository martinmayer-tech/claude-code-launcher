---
title: "ADR 0000039: install removes the hub entry through the registry"
summary: "ccl install calls a registry function to drop the old hub entry, so the registry keeps sole write access to sessions.json."
status: "proposed"
component: "registry"
version: "0.1.0"
---
# ADR-0000039 - Install removes the hub entry through the registry

**Feature:** 0000099-sessions-match-by-session-id
**Component:** registry
**File:** `docs/adr/0000039-install-removes-the-hub-entry-through-the-registry.md`
**Date:** 2026-12-07

## Context

ADR-0000031 made `ccl install` delete the files of the old hub install. The hub session entry stays in `sessions.json`, and the entry reads `running` when an unrelated `claude` process holds its old tty. The `registry` component owns that file.

## Decision

`registry` gains `RemoveByRepoPath(path)`. `Installer` gets an optional `Registry` field, and `Install` calls the function for `{DataDir}/hub` after the legacy cleanup. `install` never opens `sessions.json` itself. The stack stays Go, as `design.md` declares.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Edit `sessions.json` in `install` | No registry change | Two writers on one file | Hard Limit 5 gives the file to one component |
| Remove the entry by name `hub` | Reuses `Remove` | A user session named `hub` would go too | The repo path names the old folder exactly |

## Affected Components

| Component | Impact |
|-----------|--------|
| registry | Gains `RemoveByRepoPath` |
| install | Gains a `Registry` field and one call |
| cli | Sets the field in `defaultInstaller` |

## Consequences

**Positive:**
- The registry stays the only writer of `sessions.json`.

**Negative:**
- `install` now depends on `registry`.

**Risks:**
- A user project in the old hub folder would lose its entry. The folder sits under the ccl data folder, so this is unlikely.

## Related ADRs

- ADR-0000031
