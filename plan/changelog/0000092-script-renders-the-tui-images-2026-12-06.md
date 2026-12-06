---
title: "Changelog - 0000092-script-renders-the-tui-images"
summary: "One script renders the captured TUI frames to PNG."
status: "active"
version: "0.1.0"
---
# Changelog (0000092-script-renders-the-tui-images, 06 Dec 2026)

**Feature:** A script renders the TUI images
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `scripts/render-tui-images.sh {capture dir} {output dir}` renders each `.ansi` capture to a PNG file with `freeze`.
- Light captures get the `github` theme and a white background.
- The `tui` docs describe the script.

## Why

Each TUI step wrote its own shell loop, and one loop waited on stdin.

## Deviations

- The script runs one `freeze` for each processor at once. One at a time, 52 captures took 53 seconds. That time was over the 30-second target.
- The chart row names `light-*` files. The script also treats `*-light-*` as light, because the capture test adds a prefix.

## Validation results

Every CI gate passed in a clean clone. The script rendered 52 captures in about 11 seconds. CI has no `freeze`, so the real render test runs only on a machine that has it.

## Skipped phases

None
