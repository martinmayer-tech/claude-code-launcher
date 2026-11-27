---
title: "Story Map - 0000054-launcher-cleanup"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000054-launcher-cleanup

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Keep the launcher folder tidy | Run `ccl list` | US-001 | REQ-001 |
| Keep the launcher folder tidy | Run `ccl close` | US-001 | REQ-001 |
| Check the install | Run `ccl doctor` | US-002 | REQ-002 |
| Keep the launcher folder tidy | Prune on a timer | none | gap: out of scope |

## Gaps

- Prune on a timer: out of scope. The backlog entry names `ccl close` and `ccl list` only.
