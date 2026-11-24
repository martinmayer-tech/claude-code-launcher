---
title: "Story Map - 0000010-open-session"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000010-open-session

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Open a session | Give a short repo name | US-001 | REQ-001 |
| Open a session | Give a folder path | US-001 | REQ-001 |
| Open a session | Read the name, session id, and window id | US-001 | REQ-001 |
| Open a session | Give a folder with no `.git` | US-001 | REQ-001 |
| Name a session | Take the default name | US-002 | REQ-002 |
| Name a session | Open a second session in one repo | US-002 | REQ-002 |
| Name a session | Pass `--name` | US-002 | REQ-002 |
| Record a session | Find the entry in `sessions.json` | US-003 | REQ-003 |
| Record a session | Survive a failed registry write | US-003 | REQ-003 |
| Answer the folder-trust prompt | Read the trust state | none | gap: out of scope |
| Resume by short name | Run `ccl resume {name}` | none | gap: out of scope |

## Gaps

- Read the folder-trust state: out of scope. Claude Code keeps no readable state, so the output says the session awaits trust.
- Resume by short name: out of scope. Backlog entry 0000027 holds it.
