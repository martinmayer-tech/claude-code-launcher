---
title: "Story Map - 0000055-tui-animated-characters"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000055-tui-animated-characters

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Read the state | See a character beside each session | US-001 | REQ-001 |
| Read the state | See every frame at one width | US-004 | REQ-004 |
| Watch motion | See happy Mochi blink while a session runs | US-002 | REQ-002 |
| Watch motion | See Neko, Hamu, and the bye wave play for open, snapshot, restore, and close | US-002 | REQ-002 |
| Control motion | Start the TUI with `--no-motion` | US-003 | REQ-003 |
| Control motion | Set the motion setting with `ccl motion` | US-003 | REQ-005 |
| Watch motion | See Piyo the chick hatch after an update | none | gap: out of scope |
| Read the state | See sleepy Mochi for a session that waits for input | none | gap: out of scope |

## Gaps

- Piyo the chick: out of scope. The TUI has no update action to start it.
- Sleepy Mochi for a waiting session: out of scope. The registry has no waiting status.
