---
title: "Retrospective: 2026-12-06 - Stale initiative link fix"
summary: "A blameless review of step 4 of initiative 0000089, and the change it files."
status: "open"
---
# Retrospective: 2026-12-06 - Stale initiative link fix

> Path: `plan/retrospectives/0000093-fix-the-stale-initiative-link-2026-12-06.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000093-fix-the-stale-initiative-link
**Date:** 2026-12-06

## Summary

The step fixed one path in the `registry` docs. One stop at P0 corrected the pre-approved target.

## What helped

- The P0 link target check read both archived charts before any edit (`plan/_archive/0000093-fix-the-stale-initiative-link-2026-12-06/discovery.md`).

## What slowed the work

- The pre-approved target held no cited schema row, so P0 stopped (`plan/_archive/0000093-fix-the-stale-initiative-link-2026-12-06/build-log.md`, the `Blocked:` line).
- The P0 wall clock includes the stop and the wait before the step resumed (`plan/_archive/0000093-fix-the-stale-initiative-link-2026-12-06/build-log.md`).

## Keep

- Check the content of a pre-approved target before the edit (`plan/_archive/0000093-fix-the-stale-initiative-link-2026-12-06/discovery.md`).

## Change

- Run that check at Chart, when a human is present (`plan/postmortems/2026-12-05-wrong-link-target-stop-in-step-4.md`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Chart checks file paths in pre-approved answers | pack maintainer | `ravintio-zero/standards/roadmap-standards.md` in the pack repo | review of the pack change | backlog entry 0000794 in the pack repo, which names this retrospective |
