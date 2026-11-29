---
title: "Story Map - 0000065-tui-bubbletea-v2"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000065-tui-bubbletea-v2

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Start a command | Run `ccl --help` in a terminal that doesn't answer | US-001 | REQ-001 |
| Start a command | Run `ccl project list` in the same terminal | US-001 | REQ-001 |
| Use the TUI | Open the TUI and read each state | US-002 | REQ-002 |
| Review the change | Compare images before and after | US-003 | REQ-003 |
| Use the TUI | Press the update key or see Piyo | none | gap: out of scope |

## Gaps

- The update key and Piyo: out of scope. Step 3 owns them.
