---
title: "Story Map - 0000039-hub-supervisor-stops"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000039-hub-supervisor-stops

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Supervise the hub | Stop after 3 failed starts and open nothing | US-001 | REQ-001 |
| Restart the hub | Clear the stopped state with `ccl hub start` | US-002 | REQ-002 |
| Fail a start | Close the window that the failed start opened | US-003 | REQ-003 |
| Read the result | See the stopped state and the fix in the `ccl hub ensure` output | US-004 | REQ-004 |

## Gaps

None.
