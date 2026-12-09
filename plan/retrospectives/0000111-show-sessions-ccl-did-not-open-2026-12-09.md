---
title: "Retrospective: 2026-12-09 - Show sessions ccl did not open"
summary: "A blameless review of step 4 of initiative 0000102, and the change it files."
status: "open"
---
# Retrospective: 2026-12-09 - Show sessions ccl did not open

**Mode:** run
**Subject:** 0000111-show-sessions-ccl-did-not-open
**Date:** 2026-12-09

## Summary

The step shipped the external session rows, `enter` on them, and the refusals with no stop. Two commits failed a prose hook, and one fork could not pass both text checks.

## What helped

- The chart's Decisions rows named the reader, the label, the allowed keys, and the exact-folder rule, so the step never stopped (`## Decisions` of `initiative.md`).
- The step 3 archive gave a ready model for each plan artifact and the build log.
- A `TestMain` that points the project store at a temporary folder keeps every `cli` test off the real projects (`src/cli/main_test.go`).

## What slowed the work

- A fork that reads as passive voice failed `prose-check` when the step logged it, and `build-log-check.mjs` needs the exact text (build log, P0 note).
- Several commits failed `prose-check` on one long or passive sentence each (git log, P0 to P4).
- A guard hook blocked a `git add` with a variable path at archive time (shell run, P4).

## Keep

- Write the failing test, then the code, then log RED and GREEN with a `Note:` line for the detail.

## Change

- Let a build-log decision line pass `prose-check` when it repeats the text of a chart fork.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| A chart fork quoted in a build log passes both checks | repo maintainers | `ravintio-zero/scripts/build-log-check.mjs` or `ravintio-zero/hooks/enforcement/prose-rules.mjs` | A log line `Decision applied (initiative chart): Where the session files are read` passes `prose-check` and `build-log-check` | already open as pack backlog entry 0000705 |
