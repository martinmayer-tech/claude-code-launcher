---
title: "Retrospective: 2026-12-13 - Reopen sessions after a restart"
summary: "A blameless review of step 3, which marked the sessions that a restart ended, and the change it files."
status: "closed"
---
# Retrospective: 2026-12-13 - Reopen sessions after a restart

> Path: `plan/retrospectives/0000121-reopen-sessions-after-a-restart-2026-12-13.md`. Written by `ravintio-retrospective`.
> Blameless: a cause names a gap in a process, check, standard, or tool. Never name a person or an agent.
> Copy no credential from a log. Name the file and the line instead.

**Mode:** run
**Subject:** 0000121-reopen-sessions-after-a-restart
**Date:** 2026-12-13

## Summary

Step 3 built the restart mark, the status line, `R`, and `ccl restore`. The work took about 20 minutes. The PR then waited three days on a CI stop that the initiative branch had to clear.

## What helped

- The build log recorded the cause and the fix of the stop. The resume needed no rediscovery (`Blocked:` line in the P4 block of the archived `build-log.md`).
- A reviewer unit found the stale flag before validation (`Improve:` line for REQ-002).

## What slowed the work

- An inherited advisory failed the `gates` job, and step 3 did not own `go.mod` (`plan/postmortems/2026-12-13-govulncheck-ci-stop-in-step-3.md`).
- Step 4 landed during the stop. The second merge then hit an id clash in ADRs and backlog entries (`Merge:` line in the archived `build-log.md`).
- A reused tty made resume skip a marked session (`plan/postmortems/2026-12-13-reused-tty-rework-in-req-002.md`).

## Keep

- Log a `Blocked:` line with the exact fix in it. The resume used that line to act at once (archived `build-log.md`).

## Change

- Run the CI gates on the initiative branch at activation, so an inherited failure stops the chart before step 1 (`plan/postmortems/2026-12-13-govulncheck-ci-stop-in-step-3.md`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Run the CI gates on the initiative branch at activation. | the human | initiative tooling | a failing advisory stops the activate stage | 0000128, which names this retrospective |
