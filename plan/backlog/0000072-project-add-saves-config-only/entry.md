---
title: "Backlog Entry: 0000072 - ccl project add saves config only"
summary: "ccl project add opens a session window after it saves the project. It should only save the project, and ccl open should start the session."
status: "open"
priority: "high"
theme: "cli"
---
# Backlog Entry: 0000072 - ccl project add saves config only

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-30

---

## Problem

`ccl project add {path}` checks trust, saves the project, and opens the first session in a new Terminal window (`src/cli/project.go:146`). The contract at `src/projects/docs/interface-contract.md:35` says so. On 2026-11-30 the human added 14 projects and got 14 session windows. The human found the windows annoying. The human asked for a separate command to open a session, and for `add` to set up the config alone.

## Suggested Action

1. `ccl project add {path}` checks trust and saves the project. It opens no window and starts no session.
2. `ccl open {project}` stays the command that starts a session.
3. The success line names the next command, as in `Added project demo. Run 'ccl open demo' to start a session.`
4. The `project add` help page and the contract drop the window from "What it changes".
5. A test runs `project add` with a fake session backend and checks that it receives no `Open` call.

Breaking: `ccl project add` no longer opens a session. Nobody else uses `ccl` yet, so the change needs no flag or alias. Suggested bump: minor.

## Why Deferred

The human asked for the change after the initiative 0000063 delivery. It waits for the next run.
