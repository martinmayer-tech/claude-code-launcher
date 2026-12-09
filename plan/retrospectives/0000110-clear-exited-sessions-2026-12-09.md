---
title: "Retrospective: 2026-12-09 - Clear exited sessions"
summary: "A blameless review of step 3 of initiative 0000102, and the change it files."
status: "open"
---
# Retrospective: 2026-12-09 - Clear exited sessions

**Mode:** run
**Subject:** 0000110-clear-exited-sessions
**Date:** 2026-12-09

## Summary

The step shipped `ccl list --prune`, the 7-day drop, and the `x` key with no stop and no rework. One script call waited for input, and a hook asked for a second ack.

## What helped

- The chart's Decisions rows named the registry call, the drop timing, and the key, so the step never stopped (`## Decisions` of `initiative.md`).
- The step 2 archive gave a ready model for each plan artifact and the build log.
- The `sessions` component already held the launcher prune, so `PruneExited` sat beside it.

## What slowed the work

- `scripts/coverage-gate.sh` waits on standard input, and a call with no input held the shell for 7 minutes (build report, P2 suggestion).
- `prose-check` blocked one commit on sentence length in `design.md` (build log, P0).
- The strict-mode hook asked for the session id after the first ack held a timestamp (build log, P0).

## Keep

- Write the failing test, then the code, then log RED and GREEN with a `Note:` line for the detail.

## Change

- Name the full coverage command in `scripts/coverage-gate.sh` usage text, so a call with no input fails at once.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| The coverage gate fails at once with no input | repo maintainers | `scripts/coverage-gate.sh` | A call with a closed terminal exits 1 and prints the usage | not filed |
