---
title: "Story Map - 0000110-clear-exited-sessions"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000110-clear-exited-sessions

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Clear the list on request | Run `ccl list --prune` | US-001 | REQ-001 |
| Clear one session in the TUI | Press `x` twice on an exited session | US-002 | REQ-002, REQ-003 |
| Keep the list short | Read a list with no exited session older than 7 days | US-003 | REQ-001, REQ-002 |

## Gaps

- None.
