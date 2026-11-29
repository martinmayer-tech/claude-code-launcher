---
title: "Retrospective: 2026-11-29 - Piyo and a waiting state in the TUI"
summary: "A blameless review of step 3 of initiative 0000063, and the change it files."
status: "open"
---
# Retrospective: 2026-11-29 - Piyo and a waiting state in the TUI

**Mode:** run
**Subject:** 0000066-tui-piyo-and-waiting
**Date:** 2026-11-29

## Summary

The step shipped the update key, Piyo, and the waiting status in about 10 minutes with no self-correction and no stop. CI passed on the first push.

## What helped

- The chart carried a pre-approved schema row for the `waiting` value, so the migration proposal needed no stop (`src/registry/docs/migrations/proposed-waiting-status.md`).
- The `freeze` fallback row held the exact binary path, so image rendering needed no decision (`plan/_archive/0000066-tui-piyo-and-waiting-2026-11-29/build-log.md`, the Decisions lines).
- The Test impact scan named the tests that pin the old faces, so the five assertion changes came as one planned edit (`execution-plan.md`).

## What slowed the work

- The prose hook blocked the build-log line for the fork `freeze is not installed`, because the line must hold the fork verbatim. The step held the line until the archive commit (build log, Deviation line in P0).
- The chart row "Claude Code reports no waiting state" did not name where to look. The step searched the Claude Code binary and the session folder to settle it (`discovery.md`, findings).

## Keep

- Check an assumption against the real files before design. The session-id match on this Mac confirmed the reader's key (`verification-report.md`).

## Change

- Word each chart fork without a passive verb, and name the source that settles a fork about an outside program (backlog entry 0000069).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Chart forks avoid passive verbs and name their evidence source | pack maintainers | `ravintio-zero/standards/roadmap-standards.md`, Chart-time decisions | A build log that holds each fork verbatim commits with no prose finding | Backlog entry 0000069, naming this retrospective |
