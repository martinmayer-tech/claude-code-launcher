---
title: "Retrospective: 2026-12-09 - Project add offers the trust prompt"
summary: "A blameless review of step 5 of initiative 0000102, and the change it files."
status: "open"
---
# Retrospective: 2026-12-09 - Project add offers the trust prompt

**Mode:** run
**Subject:** 0000112-project-add-offers-the-trust-prompt
**Date:** 2026-12-09

## Summary

The step shipped the trust offer in `ccl project add` and the TUI add prompt with no stop and no failed test run. Four commits failed the prose hook on one sentence each.

## What helped

- The chart's Decisions rows named the question text, the wait, the TUI second `enter`, and the `--json` rule. The step never stopped (`## Decisions` of `initiative.md`).
- The `Backend` interface rule kept `osascript` and process runs out of `tui`, so `tui` tests needed only a fake method (`src/tui/trust_test.go`).
- The step 4 archive gave a model for every plan artifact (`plan/_archive/0000111-show-sessions-ccl-did-not-open-2026-12-09/`).

## What slowed the work

- Four commits failed `prose-check` on a passive or long sentence in `design.md`, the requirements, the changelog, and the build log (git log, P0 to P4).
- A first shell call wrote plan files by a relative path after a `cd`. The `gate-write` hook refused it, because the hook resolves paths against the project folder (shell run, P0).

## Keep

- Write the failing test, then the code. Then log RED and GREEN with a `Note:` line for the detail (`plan/_archive/0000112-project-add-offers-the-trust-prompt-2026-12-09/build-log.md`).

## Change

- Let a build-log decision line pass `prose-check` when it repeats the text of a chart fork. The same gap held back step 4.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| A chart fork quoted in a build log passes both checks | repo maintainers | `ravintio-zero/scripts/build-log-check.mjs` or `ravintio-zero/hooks/enforcement/prose-rules.mjs` | A log line `Decision applied (initiative chart): How the trust prompt is offered` passes `prose-check` and `build-log-check` | already open as pack backlog entry 0000705 |
