---
title: "Discovery - 0000130-resumed-sessions-show-once"
summary: "Raw discovery-pass findings for initiative 0000129 step 1."
---
# Discovery - 0000130-resumed-sessions-show-once

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside `plan/_archive/` |
| Git pre-flight | `feat/0000130-resumed-sessions-show-once`, cut by the driver from the initiative branch |
| Skills inbox | `empty` |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.36.0`
- Prior features (`plan/_archive/`): 0000121 and 0000122 (2026-12-10), restart reopen and project groups
- Component map: `registry` owns `sessions.json`, reads the Claude Code session files, and holds `External` and `Reconcile`
- Backlog entry 0000125 names step 1. Its two parts: hide a session file whose pid runs on a ccl row's tty, and let the row follow the new session id
- Process lister: `psLister` runs `ps -t {tty}` and returns command lines only, so no pid reaches `Reconcile`
- Queue: no item names step 1
- Repo instructions: `agent-permissions.md`, `grep-tests-before-moving-files.md`
