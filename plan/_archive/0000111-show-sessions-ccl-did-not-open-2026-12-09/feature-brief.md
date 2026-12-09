---
title: "Feature Brief - Show sessions ccl did not open"
summary: "ccl list and the TUI also show each live Claude Code session that runs in a project folder and that ccl did not open."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Show sessions ccl did not open

**Feature ID:** 0000111-show-sessions-ccl-did-not-open

## Business Goal

On 2026-12-09, a Claude Code session ran in `~/d/claude-code-launcher`, but `ccl list` showed that project's only entry as `exited`. The registry lists only the sessions that `ccl` opened. After this change, the human sees every live Claude Code session in a project folder, whoever opened it, and can bring its window forward.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Read live Claude Code sessions | As a `ccl` user, I want the registry to read the live session files of Claude Code, so that `ccl` knows every live session | must-have | 1 |
| Show external sessions | As a `ccl` user, I see each live session of a project folder in `ccl list` and the TUI with the label `external` | must-have | 1 |
| Bring an external window forward | As a `ccl` user, I press `enter` on an external row to bring its window to the front | must-have | 1 |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| registry | component-pack | existing | Reads `~/.claude/sessions/*.json` and returns the live sessions that no entry holds. Writes nothing for them. |
| cli | component-pack | existing | Keeps the rows whose folder equals a project folder. Prints them in `ccl list`. Finds the window of a pid by tty. Refuses `ccl close` on them. |
| tui | component-pack | existing | Shows the `external` label and refuses `c`, `x`, and `r` on an external row. Calls the backend on `enter`. |

### Data Ownership

The `registry` component owns `sessions.json`. External sessions never reach it. The session files of Claude Code stay owned by Claude Code, and `ccl` only reads four fields.

## Scope Boundaries

### In Scope

- A reader of `~/.claude/sessions/*.json` that decodes only `pid`, `sessionId`, `cwd`, and `status`, and skips a file whose `pid` is not alive.
- External rows in `ccl list`, `ccl list --json` (with `"external": true`), and the TUI sessions pane, for a `cwd` that equals a project folder.
- `enter` on an external row, through the tty of its `pid` and the `Focus` call.
- A refusal for `c`, `x`, `r`, and `ccl close` on an external row.
- Tests and docs for `registry`, `cli`, and `tui`.

### Out of Scope

- Writing an external session to the registry.
- Closing, resuming, or removing an external session.
- A `cwd` inside a project subfolder.
- Sessions that run in a folder that no project holds.

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A test folder holds a live session file in a project folder, one in another folder, and one whose id the registry holds. Only the first shows as `external`.

## Source

Backlog entry 0000106, filed 2026-12-09. Initiative 0000102, step 4.
