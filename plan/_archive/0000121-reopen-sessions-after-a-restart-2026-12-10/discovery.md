---
title: "Discovery - 0000121-reopen-sessions-after-a-restart"
summary: "Raw discovery findings for initiative 0000114 step 3."
---
# Discovery - 0000121-reopen-sessions-after-a-restart

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds feature folders and `docs/about.md` exists |
| Git pre-flight | `feat/0000121-reopen-sessions-after-a-restart`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.34.0`
- Prior features: 0000119 (git branch on project rows), 0000120 (waiting time), and 0000123 (coverage gate), all 2026-12-10
- Constraining ADRs: 0000003 (registry owns `sessions.json`), 0000004 (atomic write under `flock`), 0000012 (job file and exactly-once reopen), 0000027 (TUI talks to a backend interface)
- Components: `registry` owns `sessions.json`, `resume` reopens a session, `lifecycle` runs snapshot and restore, `cli` implements the TUI backend, `tui` draws
- Repo instructions: `agent-permissions.md` and `grep-tests-before-moving-files.md`
