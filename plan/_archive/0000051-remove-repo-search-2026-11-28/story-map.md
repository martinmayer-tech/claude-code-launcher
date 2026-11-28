---
title: "Story Map - 0000051-remove-repo-search"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000051-remove-repo-search

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Start a session | Open a session by project name | US-001 | REQ-001 |
| Start a session | Resume a session by project name | US-001 | REQ-001 |
| Start a session | See `ccl project add` named for an unknown name | US-002 | REQ-001 |
| List folders | List projects with `ccl project list` in place of `ccl repos` | US-003 | REQ-002 |
| Maintain the code | Remove the `repos` component and its config | US-003 | REQ-002 |
| Maintain the code | Keep `~/.ccl/` out of the code | US-003 | REQ-003 |
| Check health | Dropped on 2026-11-28: the doctor does not report the old `~/.ccl/repos.json` | US-004 | none |

## Gaps

None.
