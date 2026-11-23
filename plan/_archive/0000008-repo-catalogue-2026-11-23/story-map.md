---
title: "Story Map - 0000008-repo-catalogue"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000008-repo-catalogue

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Configure roots | Set `CCL_ROOTS` for one run | US-001 | REQ-001 |
| Configure roots | Write roots and aliases in the config file | US-001 | REQ-001 |
| Configure roots | Fall back to `~/d` with no setting | US-001 | REQ-001 |
| List repos | Run `ccl repos` and read the list | US-002 | REQ-002 |
| List repos | Run `ccl repos --json` in a script | US-002 | REQ-002 |
| Resolve a name | Give an exact name | US-003 | REQ-003 |
| Resolve a name | Give a unique prefix | US-003 | REQ-003 |
| Resolve a name | Give an ambiguous or unknown name | US-003 | REQ-003 |
| Resolve a name | Give a name with a path separator | US-003 | REQ-003 |
| Edit the config | Add a root with a `ccl` command | none | gap: out of scope |

## Gaps

- Add a root with a `ccl` command: out of scope. The operator edits `~/.ccl/repos.json` by hand.
