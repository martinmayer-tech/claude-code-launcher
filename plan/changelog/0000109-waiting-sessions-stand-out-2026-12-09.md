# Changelog (0000109-waiting-sessions-stand-out, 09 Dec 2026)

**Feature:** Waiting sessions stand out
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- A project row with a waiting session shows `! {n}` before its session count.
- The footer ends with `{n} waiting` when any session waits.
- The TUI sends one macOS notification when a session changes to `waiting`. It names the session and its project. The first load and a session that stays `waiting` send none.
- `ccl notify`, `ccl notify on`, and `ccl notify off` show and set the `notify` file. A missing file means on.
- The `projects` component gains the `notify` file. The `Backend` interface gains `NotifyEnabled` and `Notify`, and the `cli` backend runs `/usr/bin/osascript` for the second.

## Why

A waiting session showed only a badge and a pose in the right pane. A human who looked at the project list, or who worked in another window, did not learn that Claude Code waited.

## Deviations

- The call passes `--` before the title and text, which the chart did not name. It keeps a text that starts with a dash from reading as an `osascript` option.

## Validation results

- The suite with the race detector, lint, vulnerability check, coverage gate (92.3%), and file gates pass.
- The notification script compiles, and a stand-in script confirms that `--` passes both arguments to `argv`.
- A banner on a real desktop is not-verifiable in an unattended run.

## Skipped phases

None.
