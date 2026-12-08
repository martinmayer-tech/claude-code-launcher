---
title: "Discovery - 0000099-sessions-match-by-session-id"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000099-sessions-match-by-session-id

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000099-sessions-match-by-session-id`, cut by the driver from the initiative branch at 490c8cd |
| Skills inbox | empty |
| Track | light |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.27.1`
- Prior features (`plan/_archive/`): the latest is 0000092, the TUI image script (2026-12-06), and 0000093, the stale initiative link.
- Constraining ADRs: ADR-0000031 (legacy hub cleanup on install), ADR-0000035 (waiting status from Claude Code session files).
- Component map: `registry` owns `sessions.json` and `Reconcile`. `install` removes the old hub files. `sessions` has its own `namesSession` match for a command line and a session id.
- Cause: `Registry.judge` in `src/registry/reconcile.go` counts any command line that contains `claude` on the entry's tty. It never reads the entry's session id.
- Gap: `install` has no registry handle. `registry` has `Remove(name)` and no remove by repo path.
- Repo instructions: `agent-permissions.md`, `grep-tests-before-moving-files.md`.
