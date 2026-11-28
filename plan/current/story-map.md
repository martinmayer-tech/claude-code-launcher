---
title: "Story Map - 0000052-session-tui"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000052-session-tui

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Start the TUI | Run `ccl` or `ccl tui` on a terminal | US-006 | REQ-005 |
| Start the TUI | Run `ccl --help` and still read help | US-006 | REQ-005 |
| See the state | List projects with their Remote Control setting | US-001, US-005 | REQ-001 |
| See the state | List sessions with their status | US-001 | REQ-001 |
| See the state | Refresh the sessions every 2 seconds | US-001 | REQ-006 |
| Run a session | Open a session for a project | US-002 | REQ-002 |
| Run a session | Resume a past session of a project | US-002 | REQ-002 |
| Run a session | Close a session | US-003 | REQ-003 |
| Keep sessions | Snapshot and restore sessions | US-004 | REQ-004 |
| Ship the build | List each linked module and its licence | US-007 | REQ-007 |
| See the state | Change the Remote Control setting | none | gap: out of scope |

## Gaps

- Change the Remote Control setting: out of scope. The backlog entry asks only that the TUI shows it.
