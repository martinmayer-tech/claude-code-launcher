---
title: "Retrospective: 2026-12-15 - Wide project names fit the row"
summary: "A blameless review of step 4, which closed entry 0000124 with no code."
status: "open"
---
# Retrospective: 2026-12-15 - Wide project names fit the row

**Mode:** run
**Subject:** 0000133-wide-project-names-fit-the-row
**Date:** 2026-12-15

## Summary

The step showed that no wide name reaches the row and closed entry 0000124 with no code. The run took about six minutes and CI passed on the first push.

## What helped

- The chart row told P0 to check reachability first, so the run avoided a code change (`plan/_archive/0000129-ccl-sessions-stay-accurate-initiative-2026-12-19/initiative.md`, Chart outcomes item 2).
- The backlog entry named the name rule, which pointed straight at `src/projects/names.go` (`plan/_archive/0000133-wide-project-names-fit-the-row-2026-12-15/discovery.md`).

## What slowed the work

- Three commits failed the prose check on build-log lines, and one build-log check failed (`build-log.md`, Decisions lines).
- The decision-row check needs the fork text verbatim, and a long fork then breaks the 25-word sentence limit (`ravintio-zero/scripts/build-log-check.mjs:224`).
- The `CI duration` marker took the 10-second `prose` run, not the 2 minute 10 second `gates` run (`build-report.md`, Metrics note).

## Keep

- Run the reachability check in P0 before any plan work (`discovery.md`, Evidence section).

## Change

- Let a decision-row line escape the sentence-length rule, or let the row check match a shortened fork. The pack repo already holds entries 0000695 and 0000705 for this gap.
- Take the CI duration from the longest check, not the first run listed.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Decision-row lines and the sentence limit | pack maintainers | `~/d/ravintio/zero` | `build-log-check.mjs` and `prose-check.mjs` on a long fork | Entries 0000695 and 0000705 in the pack repo, which this retrospective cites |
| CI duration marker uses the longest run | pack maintainers | `ravintio-zero/standards/` | `workflow-metrics.mjs` output | Not filed. The `ravintio-zero/` copy is pack-owned, so the human decides. |
