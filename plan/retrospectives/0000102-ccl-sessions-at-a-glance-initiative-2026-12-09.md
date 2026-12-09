---
title: "Retrospective: 2026-12-09 - ccl sessions at a glance"
summary: "A blameless review of initiative 0000102, which shipped five backlog entries in five steps with no stop."
status: "open"
---
# Retrospective: 2026-12-09 - ccl sessions at a glance

**Mode:** initiative
**Subject:** 0000102-ccl-sessions-at-a-glance
**Date:** 2026-12-09

## Summary

All five steps shipped in 1 hour and 48 minutes, from 03:57 to 05:45, with no stop and no human input. The chart's pre-approved rows covered every fork the steps met.

## What helped

- The chart named each new key and checked it against `src/tui/keys.go`. No step stopped on a key, unlike step 2 of initiative 0000096 (`Decision applied` lines in each step build log).
- The chart carried the stops of the last retrospective as rows, such as the bare `Resolved:` form and the archive workaround. Each step build log logs them as applied (line 45 of each build log).
- One lane ran the steps one at a time. No step PR conflicted in the queue, and every PR merged within 7 minutes of `Ready:` (`## Merges` table, driver output).
- The `Backend` row kept every process call in the `cli` backend, so the TUI stayed free of processes across steps 1, 2, and 5.

## What slowed the work

- `prose-check` blocked commits in every step, on long or passive sentences in plan files (the five step retrospectives).
- Steps 2 and 4 logged a chart fork name verbatim, as `build-log-check.mjs` needs. The prose check then failed on that text (Zero 0000705).
- `build-log-check.mjs` failed hand-typed Wall clock rows in step 1, and `RED:` lines with extra text in step 2 (Zero 0000856).
- In step 3, `scripts/coverage-gate.sh` waited on standard input with no pipe and held the shell for 7 minutes (backlog 0000113).
- A guard hook blocked a `git add` with a variable path in step 4, and `gate-write` refused a relative path after `cd` in step 5. Both cost one retry each.
- Step 2's migration proposal cited `plan/current-initiative/initiative.md`. Delivery repointed it at the archive (Zero 0000798).

## Initiative questions

1. Charted versus shipped (steps, bumps, versions): all five steps shipped in chart order with the charted bump. Step 1 shipped `v0.29.0`, step 2 `v0.30.0`, step 3 `v0.31.0`, step 4 `v0.32.0`, and step 5 `v0.32.1`.
2. Friction that repeated across steps: the prose check on plan files, in all five steps. The chart fork wording clash appeared in steps 2 and 4.
3. Each stop and how long each step took: no step stopped. From start to merge, step 1 took 15 minutes and step 2 27 minutes. Step 3 took 18 minutes, step 4 16 minutes, and step 5 13 minutes.
4. Initiative tooling gaps:
   - The status script listed the 2026-12-07 queue stop of initiative 0000096's step 2 while this run started, because the old step log kept its name.
   - The activation script reported `checks failed on PR #81` before the checks had registered (Zero 0000707).
   - A migration proposal still cites the active chart path, which goes stale at delivery (Zero 0000798).

## Keep

- Chart rows built from the last retrospective's stops. This run had none of the stops of initiative 0000096 (step build logs, line 45).
- One lane when every step edits the TUI and the `cli` manifest (no queue conflict in PR #82 to PR #86).
- A chart row that names each new key and makes the step check it before P1.

## Change

- Let a build-log line that repeats a chart fork pass the prose check.
- Fill the Wall clock row from the phase markers with a script.
- Make `scripts/coverage-gate.sh` refuse a terminal on standard input.
- Start a new initiative with fresh step logs, so the status script shows no stop from an earlier initiative.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| A chart fork line passes the prose check | pack | `ravintio-zero/scripts/prose-check.mjs` | a prose test with a passive fork name | Zero 0000705 |
| The Wall clock row comes from the phase markers | pack | `ravintio-zero/scripts/build-log-check.mjs` | a build-log test with no hand-typed row | Zero 0000856 |
| The coverage gate refuses a terminal | ccl | `scripts/coverage-gate.sh` | a call with no pipe exits 2 at once | backlog 0000113, names this retrospective |
| Old step logs move aside at activation | pack | `ravintio-zero/scripts/initiative-activate.mjs` | a status test after activation | not filed, reported to the human in the delivery report |
| Proposals cite the archived chart path | pack | the migration proposal template | `grep -rn "plan/current-initiative" src` finds no match | Zero 0000798 |
