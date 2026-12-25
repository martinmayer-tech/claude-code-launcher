---
title: "Discovery - 0000137-live-sessions-stay-listed"
summary: "Raw discovery findings for the two session row faults."
---
# Discovery - 0000137-live-sessions-stay-listed

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside `plan/_archive/` |
| Git pre-flight | `feat/0000137-live-sessions-stay-listed`, cut from `main` at `3522609` after PR #110 merged |
| Skills inbox | `empty` |
| Track | `light` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.36.5`
- Prior features (`plan/_archive/`): 0000130 to 0000134, the steps of initiative 0000129
- Component map: `registry` owns `sessions.json`. `cli` holds the tests that open it.
- Backlog: entries 0000135 and 0000136, both pulled in. No other entry is open.
- Release size: `medium`, 8 points. The estimate is 2 points for each entry.
- `TestMain` in `src/cli/main_test.go` already replaces `projectDataDir`. It leaves `HOME` and `newLister` alone.
- `TestReq002AnExitedEntryNeverTakesAnID` in `src/registry/reconcile_test.go` guards the rule from feature 0000130.
- `TestReq001ExternalKeepsASessionOnTheTTYOfAnExitedEntry` keeps a session external when its id differs from the exited row's id.
- Repo instructions: `agent-permissions.md`, `grep-tests-before-moving-files.md`

### Past retrospectives

- 0000129, 0000131, and 0000134 are the newest records.
- Keep: prove in P0 that a fault can happen. The replay on 2026-12-19 proved the test fault.
- Change: check a criterion that needs a live ccl window before the run closes.
