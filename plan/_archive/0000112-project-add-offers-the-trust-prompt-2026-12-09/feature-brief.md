---
title: "Feature Brief - Project add offers the trust prompt"
summary: "ccl project add and the TUI add prompt offer to open Claude Code in an untrusted folder, wait for the trust flag, and then add the project."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project add offers the trust prompt

**Feature ID:** 0000112-project-add-offers-the-trust-prompt

## Business Goal

On 2026-12-07, `ccl project add` failed for `~/d/ravintio/north-star` with `ErrNotTrusted`. The human had to open Claude Code in the folder, accept the prompt, and run the add again. After this change, the add leads the human through the trust prompt and finishes by itself.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Offer the trust prompt in the CLI | As a `ccl` user, I answer yes to open Claude Code in an untrusted folder, so that `ccl project add` finishes without a second run | must-have | 1 |
| Offer the trust prompt in the TUI | As a `ccl` user, I press `enter` a second time in the add prompt to open Claude Code there and wait | must-have | 1 |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| cli | component-pack | existing | Asks the question, opens the window through the `terminal` interface, polls `CheckTrusted` every 2 seconds for up to 2 minutes, and saves the project. Implements the new `Backend` method. |
| tui | component-pack | existing | Shows the offer on an untrusted folder and calls the backend on a second `enter`. Runs no process. |

### Data Ownership

`ccl` never writes `~/.claude.json`. Claude Code owns it. The `projects` component keeps the project store. The trust window is not a registry entry.

## Scope Boundaries

### In Scope

- The question `Open Claude Code in {folder} to accept the trust prompt? [y/N]` in `ccl project add` on a terminal.
- A Terminal window that runs `claude` in the folder, a poll every 2 seconds, and a 2-minute limit.
- The TUI offer on a second `enter`, and a status line that says it waits.
- Tests and docs for `cli` and `tui`.

### Out of Scope

- Writing `~/.claude.json`.
- A registry entry for the trust window, and closing that window.
- Any change to `CheckTrusted`.

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] With a fake terminal and a fake state file that turns trusted after the window opens, the add succeeds. With one that never turns trusted, the add fails and names the folder.

## Source

Backlog entry 0000107, filed 2026-12-09. Initiative 0000102, step 5.
