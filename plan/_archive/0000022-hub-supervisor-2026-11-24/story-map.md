---
title: "Story Map - 0000022-hub-supervisor"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000022-hub-supervisor

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Check the hub | Read the registry entry | US-001 | REQ-001 |
| Check the hub | Test the tty for a `claude` process | US-001 | REQ-001 |
| Check the hub | Reopen a missing hub once | US-001 | REQ-001 |
| Limit the restarts | Record each start | US-002 | REQ-002 |
| Limit the restarts | Stop at three starts in ten minutes | US-002 | REQ-002 |
| Limit the restarts | Write `hub unhealthy` | US-002 | REQ-002 |
| Respect the update | Take the lifecycle lock | US-003 | REQ-003 |
| Respect the update | Skip while a job is open | US-003 | REQ-003 |
| Run unattended | Write the launch agent plist | US-004 | REQ-004 |
| Run unattended | Load and unload the agent | US-004 | REQ-004 |
| Run unattended | Keep the Mac awake | none | gap: out of scope |
| Run unattended | Install the agent from `ccl install` | none | gap: out of scope |

## Gaps

- Keep the Mac awake: out of scope. The human's own `caffeinate` does it.
- Install the agent from `ccl install`: out of scope. Step 12 owns install.
