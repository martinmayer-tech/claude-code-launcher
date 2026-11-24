---
title: "Story Map - 0000024-install-doctor-guide"
summary: "The backbone of activities and steps, with the requirement that covers each step."
---
# Story Map - 0000024-install-doctor-guide

> Each row is one step under an activity. The Requirement cell names a requirement or a gap.

## Backbone

| Activity | Step | Story | Requirement |
|----------|------|-------|-------------|
| Install | Copy the binary to the fixed path | US-001 | REQ-001 |
| Install | Sign the binary | US-001 | REQ-001 |
| Install | Write the hub folder and the agent | US-001 | REQ-001 |
| Install | Run the three probes | US-004 | REQ-004 |
| Uninstall | Remove the agent, the binary, and the data | US-002 | REQ-002 |
| Uninstall | Remove the empty folders | US-002 | REQ-002 |
| Check health | Report each check with a level and a fix | US-003 | REQ-003 |
| Check health | Check Claude Code, auth, and Remote Control | US-003 | REQ-003 |
| Check health | Check sleep and window restore | US-003 | REQ-003 |
| Check health | Probe the Automation grant from each context | US-004 | REQ-004 |
| Learn the limits | Read the security model, the lid limit, and recovery | US-005 | REQ-005 |
| Learn the limits | Package `ccl` with Homebrew | none | gap: out of scope |
| Learn the limits | Notarise the binary | none | gap: out of scope |

## Gaps

- Package `ccl` with Homebrew: out of scope. The backlog entry asks for a fixed-path install.
- Notarise the binary: out of scope. Ad-hoc signing or `CCL_SIGN_ID` covers the entry.
