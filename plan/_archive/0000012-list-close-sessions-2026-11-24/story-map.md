---
title: "Story Map - 0000012-list-close-sessions"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000012-list-close-sessions

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| List sessions | Run `ccl list` | US-001 | REQ-001 |
| List sessions | Read the reconciled status | US-001 | REQ-001 |
| List sessions | Run `ccl list --json` | US-001 | REQ-001 |
| List sessions | List with no registry file | US-001 | REQ-001 |
| Close a session | Run `ccl close {name}` | US-002 | REQ-002 |
| Close a session | Close a session that ignores `/exit` | US-002 | REQ-002 |
| Close a session | Close a tty that runs another process | US-002 | REQ-002 |
| Close a session | Resume the closed session later | none | gap: out of scope |
| Close all sessions | Run `ccl close --all` | US-003 | REQ-003 |
| Close all sessions | Leave the hub open | US-003 | REQ-003 |
| Drive Terminal | List the open windows | US-004 | REQ-004 |
| Drive Terminal | Type one line into a window | US-004 | REQ-004 |
| Close by prefix | Run `ccl close {prefix}` | none | gap: out of scope |

## Gaps

- Resume the closed session later: out of scope. Step 7 shipped `ccl resume`, and the closed entry keeps its session id for it.
- Close by prefix: out of scope. The backlog entry says that `close` accepts a registry name only.
