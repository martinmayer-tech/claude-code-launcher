---
title: "ADR 0000035: Read the waiting status from the Claude Code session files"
summary: "The registry reads the status of each session from the files that Claude Code writes, and adds a waiting value."
status: "proposed"
component: "registry"
version: "0.1.0"
---
# ADR-0000035 - Read the waiting status from the Claude Code session files

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Component:** registry
**File:** `docs/adr/0000035-read-the-waiting-status-from-claude-code-session-files.md`
**Date:** 2026-11-29

## Context

The TUI shows sleepy Mochi for an exited session, because the registry has no waiting status. Claude Code 2.1.332 writes `~/.claude/sessions/{pid}.json` for each live process. The file holds `sessionId`, `status`, and `waitingFor`. The status values include `busy`, `idle`, `shell`, and `waiting`. `ccl` passes `--session-id` when it opens a session, so each registry entry can find its file.

## Decision

The registry adds status `waiting`. `Reconcile` takes the `running` verdict and changes it to `waiting` when the file with the entry's `sessionId` reports `status: "waiting"`. A reader behind an interface decodes only `sessionId` and `status`. Any failure leaves `running`. The registry writes no Claude Code file. `Status.Live()` is true for `running` and `waiting`, and callers that meant "alive" use it.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Install a Claude Code hook that writes a state file | Uses a documented extension point | Changes the user's Claude Code settings | The step must not change Claude Code settings. |
| Keep `running` and add a separate `waiting` field | No new status value | Every reader checks two fields | The chart approved a new status value. |
| Read the terminal screen for a prompt | Needs no Claude Code file | Fragile and slow | The text of a prompt changes between releases. |

## Affected Components

| Component | Impact |
|-----------|--------|
| registry | Adds `StatusWaiting`, `Live()`, and the reader. |
| lifecycle | The snapshot uses `Live()`. |
| tui | Draws sleepy Mochi for `waiting`. |

## Consequences

**Positive:**
- The TUI tells a waiting session from an exited one.
- The change is additive, and an old `sessions.json` loads as before.

**Negative:**
- The registry now depends on an undocumented Claude Code file.
- Each refresh reads one directory.

**Risks:**
- A later release can rename the fields. The reader then leaves `running`.

## Related ADRs

- ADR-0000027 - extends

## Supersedes

- none

## Superseded By

- none
