---
title: "Retrospective: 2026-12-07 - Copy and paste in the TUI"
summary: "A blameless review of the 0000100 run and the changes it files."
status: "open"
---
# Retrospective: 2026-12-07 - Copy and paste in the TUI

**Mode:** run
**Subject:** 0000100-copy-and-paste-in-the-tui
**Date:** 2026-12-07

## Summary

The run shipped paste into the prompts, copy on select, and the clipboard backend in one PR (#78) with green CI. P0 stopped for about 280 minutes on a key clash, and the build phases took about 16 minutes.

## What helped

- A test over every view found a footer press that shifted the footer keys. The fix restored the focus before a drag (build log, deviation line in P2).
- A pseudo terminal run of the real binary showed that paste and copy work end to end. The unit tests alone did not show it (`plan/_archive/0000100-copy-and-paste-in-the-tui-2026-12-07/verification-report.md`).
- The approved-requires test stopped a new direct dependency before the PR (`TestReq004GoModDirectRequiresAreApproved`, build log, deviation line in P2).

## What slowed the work

- The chart bound `c` to copy while `c` closes a session, so P0 stopped (build log, `Blocked:` line at 14:01, `Resolved:` line at 18:41).
- The design named `x/ansi` before anyone read the approved-requires test, so u3 changed its approach after a first draft (build log, P2 deviation line).
- `git rm -r plan/current` refused while the build log held staged changes, and `block-forced-add` blocked a command with a shell variable. The same gap appears in the 0000099 retrospective.

## Keep

- The pseudo terminal check in P3 for any change that reads terminal input (`verification-report.md`).

## Change

- Chart should check each key that a backlog entry adds against the product's keymap (postmortem `plan/postmortems/2026-12-07-key-clash-stop-in-step-2.md`).
- Ship Step 4 should name the staged-change refusal and the literal-path rule. Entry 0000852 already holds this, and this run hit it again.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Check added keys against the keymap at Chart | pack maintainers | `ravintio-zero/standards/roadmap-standards.md` in the pack repo | A chart test with an entry that adds a bound key | Backlog entry 0000853 in the pack repo, naming this retrospective |
| Name the staged-change refusal and the literal-path rule in ship Step 4 | pack maintainers | `ravintio-zero/skills/ravintio-ship/SKILL.md` | A ship dry run that archives with a staged build log | Backlog entry 0000852 in the pack repo, which this run confirms |
