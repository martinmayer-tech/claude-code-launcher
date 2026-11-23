---
title: "Discovery - 0000014-resume-session"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000014-resume-session

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | The repo holds source under `src/` and three archived runs in `plan/_archive/`. |
| Git pre-flight | Branch `feat/0000014-resume-session`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`product.yml`): `0.3.0`. The charted minor bump releases `0.4.0` at merge.
- Prior features (`plan/_archive/`): 0000002-scaffold-and-gates, 0000004-terminal-adapter, 0000006-session-registry, all 2026-11-23.
- Constraining ADRs: 0000001 allows the Go standard library only. 0000002 makes commands register from `init` in `src/cli/`. 0000004 and 0000005 fix the registry write and the AppleScript rules. 0000006 fixes the private launcher script.
- Component map: `cli` (entry point), `registry` (owns `sessions.json`), `terminal` (opens and closes windows). No component owns repo data yet. Step 4 has not merged.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Backlog entry 0000015 gives the scope. Chart decisions cover two forks: Remote Control with `--resume`, and transcript drift.
- Transcript format, read from local `~/.claude/projects/*/*.jsonl` files (structure only, no content): each line is one JSON object with `type`. The `custom-title`, `ai-title`, and `last-prompt` records carry `customTitle`, `aiTitle`, and `lastPrompt`. Records of conversation turns carry `cwd`, `sessionId`, and `entrypoint`. A `-p` run has `entrypoint` `sdk-cli`.
- Gap: step 4 (repo catalogue) has not landed. Step 7 lists only steps 2 and 3 as predecessors, so `{repo}` resolves as a folder path in this step.
- Gap: step 2 has no window lister, and the registry holds no session id until step 5. Detection of an open session scans processes.
- Retrospectives: the newest record concerns the pack suite time budget. It does not affect this step.
