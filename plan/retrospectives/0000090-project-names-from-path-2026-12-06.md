---
title: "Retrospective: 2026-12-06 - Project names from the path"
summary: "A blameless review of the run that names new projects after their path."
status: "closed"
---
# Retrospective: 2026-12-06 - Project names from the path

**Mode:** run
**Subject:** 0000090-project-names-from-path
**Date:** 2026-12-06

## Summary

The default project name now follows the path below the projects folder. The run met no stop and needed one second attempt.

## What helped

- The chart rows answered every fork, so no stop occurred (build-log `Decision applied` lines).
- An `expect` script drove the real TUI and verified both prompt criteria (`verification-report.md` in the archive).

## What slowed the work

- The design named a status line that an open prompt hides (postmortem `plan/postmortems/2026-12-06-hidden-status-line.md`).
- The run logged the `Rework:` marker at P4 rather than at the second attempt (build-log `Rework: REQ-003` line). Ship's log check then required a postmortem late.

## Keep

- Driving the built TUI in a pseudo-terminal during validation (`verification-report.md`).

## Change

- Make the plan phase read the code that draws a message that a requirement names (postmortem above).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Read the drawing code for a named UI message at plan time | RAVINTIO Zero | plan skill | review at pickup | RAVINTIO Zero backlog entry 0000796, uncommitted, shared with the postmortem |
