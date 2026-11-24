---
title: "Story Map - 0000016-snapshot-restore"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000016-snapshot-restore

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Keep job state | Write each phase before the next action | US-001 | REQ-001 |
| Keep job state | Hold the lock while a job runs | US-001 | REQ-001 |
| Keep job state | Take over a stale lock | US-001 | REQ-001 |
| Snapshot and close | Run `ccl snapshot` | US-002 | REQ-002 |
| Snapshot and close | Leave the hub and stopped sessions out | US-002 | REQ-002 |
| Snapshot and close | Report a close that fails | US-002 | REQ-002 |
| Restore | Run `ccl restore` | US-003 | REQ-003 |
| Restore | Finish a job that stopped | US-003 | REQ-003 |
| Restore | Skip a missing repo | US-003 | REQ-003 |
| Restore | Update and restart around the job | none | gap: out of scope |

## Gaps

- Update and restart around the job: out of scope. Step 9 owns the launchd job and calls this one.
