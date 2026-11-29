---
title: "Story Map - 0000064-standard-cli-help"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000064-standard-cli-help

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Read help | Run `ccl --help` and read the command list | US-001 | REQ-001 |
| Read help | Run `ccl {command} --help` or `ccl help {command}` | US-001 | REQ-001 |
| Read help | Run `ccl project add --help` for a subcommand | US-001 | REQ-001 |
| Know the effect | Read what the command changes on its page | US-002 | REQ-002 |
| Stay safe | Add a help flag to a call and run nothing | US-003 | REQ-003 |
| Recover | Read the pointer after a usage error | US-004 | REQ-004 |
| Read help | Read help for the TUI keys | none | gap: out of scope |

## Gaps

- Help for the TUI keys: out of scope. The TUI has its own footer.
