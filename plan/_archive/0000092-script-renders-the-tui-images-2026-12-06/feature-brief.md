---
title: "Feature Brief - A script renders the TUI images"
summary: "One script renders every captured TUI frame to PNG."
status: "approved"
version: "0.1.0"
---
# Feature Brief - A script renders the TUI images

**Feature ID:** 0000092-script-renders-the-tui-images

## Business Goal

Each TUI step wrote its own shell loop to render captured frames with `freeze`. One loop waited on stdin and cost about two minutes. One script holds the flags and the stdin fix.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Render script | As a developer of `ccl`, I run one script, so that every captured frame becomes a PNG | should-have | 1 |

## Scope Boundaries

### In Scope
- `scripts/render-tui-images.sh {capture dir} {output dir}`, its tests, and docs

### Out of Scope
- A new font, a change to the capture test, and a CI install of `freeze`

### Deferred
- Nothing deferred

## Acceptance Criteria

- [ ] The script renders every `.ansi` file in a test folder to PNG and exits 0 in under 30 seconds
