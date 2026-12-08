---
title: "Retrospective: 2026-12-07 - Stale chart link fix"
summary: "A blameless review of step 3 of initiative 0000096, and the change it files."
status: "open"
---
# Retrospective: 2026-12-07 - Stale chart link fix

> Path: `plan/retrospectives/0000101-fix-the-stale-chart-link-2026-12-07.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000101-fix-the-stale-chart-link
**Date:** 2026-12-07

## Summary

The step fixed one path in the `projects` docs. The run had no stop and no rework.

## What helped

- The P0 link target check read the archived chart before any edit (`plan/_archive/0000101-fix-the-stale-chart-link-2026-12-07/build-log.md`, the `Link target check:` line).
- The chart row named the exact target, so P0 asked no question.

## What slowed the work

- The design listed `src/projects/docs/` and not `src/projects/component.yml`. `gate-write` blocked the version bump until the design gained the path (`plan/_archive/0000101-fix-the-stale-chart-link-2026-12-07/build-log.md`, the `Deviation:` line).

## Keep

- Check the content of a pre-approved target before the edit (`plan/_archive/0000101-fix-the-stale-chart-link-2026-12-07/discovery.md`).

## Change

- Tell P0 to list the component manifest when a step bumps a component version.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| P0 lists the component manifest for a version bump | pack maintainer | the light-discovery reference in the pack repo | a light design for a docs-only step passes `gate-write` for the manifest edit | backlog entry 0000851 in the pack repo, which names this run |
