---
title: "Story Map - 0000050-remote-control-setting"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000050-remote-control-setting

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Choose the setting | Store the setting in the project folder | US-001 | REQ-001 |
| Choose the setting | Turn the setting on or off by command | US-002 | REQ-002 |
| Start a session | Open with the flag only when the setting is on | US-003 | REQ-003 |
| Start a session | Resume with the flag only when the setting is on | US-003 | REQ-003 |
| See the setting | Show the setting in `ccl list` and `ccl project list` | US-004 | REQ-004 |
| Start a session | Start the hub session | none | gap: out of scope |

## Gaps

- Start the hub session: out of scope. Step 5 of initiative 0000041 removes the hub.
