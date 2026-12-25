---
title: "Story Map - 0000137-live-sessions-stay-listed"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000137-live-sessions-stay-listed

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Run the tests | Run `go test ./...` on a Mac that uses ccl | US-001 | REQ-001 |
| Run the tests | Keep the real session list unchanged | US-001 | REQ-001 |
| Read the session list | Run `ccl list` while a row reads `exited` and its session runs | US-002 | REQ-002 |
| Read the session list | See a session that only an `exited` row holds | US-002 | REQ-003 |

## Gaps

- none
