---
title: "Story Map - 0000020-hub-session"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000020-hub-session

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Prepare the hub | Write the trust rules | US-001 | REQ-001 |
| Prepare the hub | Write the `ccl` skill | US-001 | REQ-001 |
| Prepare the hub | Write the allowlist | US-001 | REQ-001 |
| Start the hub | Run `ccl hub start` | US-002 | REQ-002 |
| Start the hub | Read the session id and window id | US-002 | REQ-002 |
| Start the hub | Start with a plain session named hub | US-002 | REQ-002 |
| Keep one hub | Run `ccl hub start` twice | US-003 | REQ-003 |
| Keep one hub | Start two hubs at once | US-003 | REQ-003 |
| Restart the hub | Resume the hub session | US-004 | REQ-004 |
| Restart the hub | Read the update status | US-004 | REQ-004 |
| Restart the hub | Restart a hub that failed | none | gap: out of scope |
| Install the hub | Write the hub folder at install time | none | gap: out of scope |

## Gaps

- Restart a hub that failed: out of scope. Step 11 owns the supervisor.
- Write the hub folder at install time: out of scope. Step 12 owns install.
