---
title: "Story Map - 0000018-update-restart"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000018-update-restart

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Record the update | Write the status file before and after each step | US-001 | REQ-001 |
| Record the update | Keep secrets and Remote Control URLs out | US-001 | REQ-001 |
| Run the update | Find the cask | US-002 | REQ-002 |
| Run the update | Upgrade with a timeout | US-002 | REQ-002 |
| Run the update | Reopen every session when the upgrade fails | US-002 | REQ-002 |
| Order the hub | Close the hub with the other sessions | US-003 | REQ-003 |
| Order the hub | Reopen the hub last | US-003 | REQ-003 |
| Start the job | Run `ccl update` or `ccl restart` | US-004 | REQ-004 |
| Start the job | Write the plist and run `launchctl bootstrap` | US-004 | REQ-004 |
| Start the job | Refuse while a job is open | US-004 | REQ-004 |
| Read the status | Print the status file in a command | none | gap: out of scope |

## Gaps

- Print the status file in a command: out of scope. The doctor in step 12 may read the file.
