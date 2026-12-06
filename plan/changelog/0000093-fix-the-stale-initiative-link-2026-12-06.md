# Changelog (0000093-fix-the-stale-initiative-link, 06 Dec 2026)

**Feature:** Fix a stale initiative link
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- The `registry` migration proposal `proposed-waiting-status.md` now cites the archived chart of initiative 0000063.
- The `registry` component version is 0.3.1.

## Why

The old path, `plan/current-initiative/initiative.md`, named whichever initiative was active. A reader reached the wrong chart.

## Deviations

- The chart pre-approved the 0000076 archive as the target. That chart holds no `registry` schema row. The human approved the 0000063 archive on 2026-12-05.

## Validation results

- `grep -rn "plan/current-initiative" src` finds no match.
- The Go CI gates pass. 671 tests pass, and coverage is 92.1%.

## Skipped phases

- P1, by chart row for step 4
