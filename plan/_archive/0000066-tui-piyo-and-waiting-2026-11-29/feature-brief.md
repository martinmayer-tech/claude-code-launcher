---
title: "Feature Brief - Piyo and a waiting state in the TUI"
summary: "Adds an update key with Piyo the chick, and a waiting status that Claude Code reports."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Piyo and a waiting state in the TUI

**Feature ID:** 0000066-tui-piyo-and-waiting

## Business Goal

The TUI cannot run `ccl update`, and it shows sleepy Mochi for an exited session because the registry has no waiting status. The step adds an update key with Piyo the chick. It also reports a waiting session with sleepy Mochi and gives an exited session its own face.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Update key and Piyo | As a launcher user, I press `u` in the TUI and confirm, so that Claude Code upgrades and every session reopens without leaving the screen. | must-have | 1 |
| Waiting status | As a launcher user, I see sleepy Mochi on a session that waits for my input, so that I know which window needs me. | must-have | 1 |

## Waves

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | Both features | The model tests and the width tests pass and CI is green |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | existing | The update key, Piyo, and the faces for waiting and exited |
| cli | component-pack | existing | `Backend.Update` and `Backend.UpdateStatus` over the update job |
| registry | component-pack | existing | The `waiting` status, read from the Claude Code session files |
| lifecycle | component-pack | existing | A snapshot keeps a waiting session |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| sessions.json | registry | none |
| update.json | lifecycle | cli (read only, through `lifecycle.ReadStatus`) |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| registry | `~/.claude/sessions/{pid}.json` | file read | `sessionId` and `status`. Registry reads, never writes. |

## Stack

Go, `go test`, GitHub Actions. No change.

## Scope Boundaries

### In Scope
- Key `u` with a confirmation in the status line, `Backend.Update`, `Backend.UpdateStatus`, and Piyo.
- Registry status `waiting` and its reader of the Claude Code session files.
- Sleepy Mochi for `waiting` and a new face for `exited`.
- Snapshot keeps a `waiting` session.

### Out of Scope
- Any change to Claude Code settings or hooks.
- Showing what a session waits for.

### Deferred
- none

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Refresh cost | One directory read of small JSON files each 2 seconds | Test with a fake reader |

## Constraints and Assumptions

### Constraints
- The registry must not write the Claude Code files.
- `ccl update` closes and reopens every session, so the key asks first.

### Assumptions
- A session file whose `sessionId` equals the registry entry's `sessionId` describes that session. Impact if wrong: the status stays `running`.
- The session file reports `waiting` while Claude Code waits for input. Impact if wrong: the status stays `running`.

## Scenario Paths

**Happy path:** The human presses `u`, then `u` again. Piyo shows an egg while the job runs. When the job finishes, Piyo hatches and the status line reports the outcome.

> The human presses `u`, then `u` again. Piyo `( ◯ )` shows while the job runs, then `( •ө• )` when it finishes.

**First-run path:** With no `update.json` and no Claude Code session files, the TUI shows the same screen as before. No session reads `waiting`.

> No session files exist. Every live session reads `running`.

**Error / sad path:** If `Update` fails, the status line shows the error and Piyo does not play. A session file that can't be read leaves the status as `running`.

> The status line shows `error: ...` and no Piyo.

**Cross-session continuity:** The update job outlives the TUI. A TUI that starts while a job runs shows no Piyo, because it didn't start the job.

> Old `sessions.json` files hold no `waiting` value and load as before.

## Acceptance Criteria

- [ ] A model test sends the update key and its confirmation, sees the fake backend receive `Update`, and sees the Piyo frames in sequence.
- [ ] Every Piyo frame has one column width, as `go-runewidth` measures it.
- [ ] A reconcile test with a session file that reports `waiting` gives the entry status `waiting`. Without the file it stays `running`.
- [ ] A model test shows sleepy Mochi for `waiting` and a different face for `exited`.
- [ ] A snapshot keeps a `waiting` session.
