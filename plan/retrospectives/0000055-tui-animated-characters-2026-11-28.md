---
title: "Retrospective: 2026-11-28 - Animated kawaii characters in the TUI"
summary: "A blameless review of step 7 of initiative 0000041, which added the animated characters."
status: "open"
---
# Retrospective: 2026-11-28 - Animated kawaii characters in the TUI

> Path: `plan/retrospectives/0000055-tui-animated-characters-2026-11-28.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000055-tui-animated-characters
**Date:** 2026-11-28

## Summary

Step 7 added five animated characters, `--no-motion`, and the `motion` setting. The run took about 15 minutes with no stop. The backlog entry named two characters that the TUI cannot drive, so the design deferred them.

## What helped

- Six chart `## Decisions` rows answered the glyph width, timer cost, and motion setting forks, so P0 asked no question (`plan/_archive/0000055-tui-animated-characters-2026-11-28/build-log.md`, Decision lines).
- Padding each frame set and a width test that cross-checks `go-runewidth` against `lipgloss.Width` found no glyph that needed a swap (`src/tui/characters_test.go`).
- A pseudo terminal run with a seeded `sessions.json` showed the animation and the motion switches on the real binary (`verification-report.md` in the archive).

## What slowed the work

- Two writes failed because the gate-write hook needs the sentinel and resolves relative paths from the shell folder (build log, P1 and P0 start).
- The chart named Piyo and a waiting state with no data source or TUI action, so P0 deferred both (`plan/backlog/0000061-tui-piyo-and-waiting-state/entry.md`).
- The units logged no RED line, as in the step 3 and step 4 retrospectives (`plan/retrospectives/0000052-session-tui-2026-11-28.md`).

## Keep

- Chart-time decision rows for forks that a test can't settle, such as glyph width and timer cost (`plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md`, `## Decisions`).

## Change

- Chart the backlog entry against the data that exists. A character with no state source belongs in a later step from the start (`plan/backlog/0000061-tui-piyo-and-waiting-state/entry.md`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Add Piyo and a waiting state when their sources exist | the `tui` step owner | `src/tui/characters.go` | A model test for the update key and Piyo frames | 0000061, which names this retrospective |
