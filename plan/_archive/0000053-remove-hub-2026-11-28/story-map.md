---
title: "Story Map - 0000053-remove-hub"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000053-remove-hub

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Install | Run `ccl install` on a Mac with the old hub | US-002 | REQ-001 |
| Install | Run `ccl uninstall` on a Mac with the old hub | US-002 | REQ-001 |
| Install | Run `ccl install` on a Mac that never ran the hub | US-002 | REQ-001 |
| Use the commands | Run `ccl hub` | US-001 | REQ-002 |
| Use the commands | Run `ccl list` and read the columns | US-003 | REQ-003 |
| Use the commands | Run `close --all`, `snapshot`, and `update` | US-003 | REQ-003 |
| Use the commands | Load an old `sessions.json` or `job.json` | US-003 | REQ-003 |
| Check the setup | Run `ccl doctor` | US-004 | REQ-004 |
| Keep the old hub window | Close a hub window that stays open after install | none | gap: out of scope |

## Gaps

- Close a leftover hub window: out of scope. The chart orders the cleanup of files and the job, not of open windows.
