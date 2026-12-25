---
title: "Retrospective: 2026-12-25 - Live sessions stay listed"
summary: "A blameless review of feature 0000137, which isolated the cli tests and let an exited row return for its own session."
status: "open"
---
# Retrospective: 2026-12-25 - Live sessions stay listed

**Mode:** run
**Subject:** 0000137-live-sessions-stay-listed
**Date:** 2026-12-25

## Summary

The run shipped both backlog fixes as version 0.36.6. P1 to P4 took about one hour. P0 spanned five days of waits for the human.

## What helped

- The replay on 2026-12-19 had already proved the test fault, so P0 needed no new proof (`plan/_archive/0000137-live-sessions-stay-listed-2026-12-25/discovery.md`).
- Copies of the real session data let P3 compare the branch binary with 0.36.5 and leave the real file unchanged (`verification-report.md` in the archive).
- A diff review after the TDD tracks found the second-reconcile fault before validation (`build-log.md`, `Rework: REQ-002`).

## What slowed the work

- Two parallel tracks shared one git index. Commit `539f16e` holds both tracks' files.
- `gate-write` refused a repo instruction file during ship, because the design did not list its folder (`plan/postmortems/2026-12-25-second-reconcile-rework-in-req-002.md`).
- The build log check found three gaps at ship. The P4 completion line, the docs unit markers, and the postmortem line were missing (`build-log.md`).

## Keep

- Verify a registry change on a copy of the real data, with the old and new binaries side by side (`verification-report.md` in the archive).

## Change

- Commit each parallel unit with a pathspec, so it takes only its own files (commit `539f16e`).
- Test a second reconcile for each `Reconcile` status rule (commit `2ffd535`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Parallel units commit with a pathspec | pack | `ravintio-zero/standards/agent-dispatch-standards.md` | a run with two tracks gives one commit per track | 0000139, from this retrospective |
| Test a second reconcile | the human | `ravintio-overrides/instructions/test-a-second-reconcile.md` | P0 reads the instruction into the design | 0000138, from this retrospective |
