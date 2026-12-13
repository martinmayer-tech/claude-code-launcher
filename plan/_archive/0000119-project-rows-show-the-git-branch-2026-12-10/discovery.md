---
title: "Discovery - 0000119-project-rows-show-the-git-branch"
summary: "Raw discovery-pass findings for step 1 of initiative 0000114."
---
# Discovery - 0000119-project-rows-show-the-git-branch

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `src/` beside `plan/_archive/` |
| Git pre-flight | initiative step, the driver cut `feat/0000119-project-rows-show-the-git-branch` |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.32.1`
- Prior features (`plan/_archive/`): 0000108 to 0000112, all dated 2026-12-09, are the latest.
- Constraining ADRs: ADR-0004 (agent permissions).
- Components: `tui` draws the project rows and calls `cli` through `Backend`. `cli` owns `ccl project list`.
- Repo instructions: `agent-permissions.md` and `grep-tests-before-moving-files.md`.
- Queue: no item names step 1.
