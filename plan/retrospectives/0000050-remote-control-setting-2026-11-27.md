---
title: "Retrospective: 2026-11-27 - Remote Control as a per-project setting"
summary: "A blameless review of step 2 of initiative 0000041, and the changes it files."
status: "open"
---
# Retrospective: 2026-11-27 - Remote Control as a per-project setting

**Mode:** run
**Subject:** 0000050-remote-control-setting
**Date:** 2026-11-27

## Summary

Step 2 shipped the per-project Remote Control setting in about 8 minutes, with green CI on the first run. A parallel merge forced one conflict fix and exposed a duplicate ADR number.

## What helped

- The chart's `## Decisions` rows answered each fork, so P0 stopped for nothing (build log lines `Decision applied (initiative chart)`).
- The step 1 archive gave a format for each plan artifact, so P1 needed no template reads.
- The lint and format run before each code commit left no fix commit (build log `Done:` lines for U-projects and U-cli).

## What slowed the work

- The prose check blocked four commits on a passive phrase or a long sentence, and each fix cost a retry.
- A reopen through `lifecycle` would have turned the hub's Remote Control off. A grep for every `resume.Request` caller found it before it shipped.
- Step 6 merged first, so the PR conflicted on `plan/backlog/index.md` (build report, merge notes).

## Keep

- The grep for each caller of a changed request type, before the design closes.
- The chart-time schema approval rows (`plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md`).

## Change

- Run the prose check on a draft artifact before its first commit.
- Reserve ADR numbers in a way that parallel steps share (backlog entry 0000058).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Share the ADR counter across step worktrees | pack maintainer | `ravintio-zero/scripts/reserve-id.mjs` | Two parallel steps get different ADR numbers | 0000058 |
