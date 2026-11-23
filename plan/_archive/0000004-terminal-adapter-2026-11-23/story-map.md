---
title: "Story Map - 0000004-terminal-adapter"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000004-terminal-adapter

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Test ccl | Call a Go interface with a fake | US-001 | REQ-001 |
| Open a session | Pass a repo name to claude safely | US-002 | REQ-002 |
| Maintain ccl | Keep user text out of AppleScript | US-003 | REQ-003 |
| Open a session | Read a clear permission error | US-004 | REQ-004 |
| Maintain ccl | Run one suite on the fake and real Terminal | US-005 | REQ-005 |
| Open a session | Run `ccl open` from a shell | none | gap: out of scope |

## Gaps

- Run `ccl open` from a shell: out of scope. Step 5 adds the command.
