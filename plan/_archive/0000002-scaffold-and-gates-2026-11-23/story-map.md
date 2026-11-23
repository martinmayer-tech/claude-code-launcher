---
title: "Story Map - 0000002-scaffold-and-gates"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000002-scaffold-and-gates

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Run ccl | Read the version | US-001 | REQ-001 |
| Extend ccl | Add a command in its own file | US-002 | REQ-002 |
| Run ccl | Check the environment | US-003 | REQ-003 |
| Maintain ccl | Pass every gate in CI | US-004 | REQ-004 |
| Run ccl | Install through Homebrew | none | gap: out of scope |

## Gaps

- Install through Homebrew: out of scope. Packaging belongs to a later step.
