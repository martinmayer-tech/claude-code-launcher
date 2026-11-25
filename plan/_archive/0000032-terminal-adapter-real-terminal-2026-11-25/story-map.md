---
title: "Story Map - 0000032-terminal-adapter-real-terminal"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000032-terminal-adapter-real-terminal

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Open a session | Read the window id and tty from `open.applescript` | US-001 | REQ-001 |
| List sessions | Read all windows within the timeout | US-002 | REQ-002 |
| Probe the grant | Keep the launcher after a failed probe | US-003 | REQ-003 |
| Read doctor output | Read a fix that names the failure | US-004 | REQ-004 |
| Close a session | Close a window that runs a program | US-006 | REQ-006 |
| Build the binary | Keep the binary out of git | US-005 | REQ-005 |

## Gaps

None.
