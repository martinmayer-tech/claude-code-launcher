---
title: "Discovery - 0000120-waiting-sessions-show-how-long"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000120-waiting-sessions-show-how-long

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `source in src/ beside plan/_archive` |
| Git pre-flight | `feat/0000120-waiting-sessions-show-how-long, cut by the driver from the initiative branch` |
| Skills inbox | `empty` |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`product.yml`, `docs/about.md`): `0.33.0`
- Prior features: 0000109 marks and counts waiting sessions. 0000111 lists external sessions. 0000119 adds the git branch.
- Constraining ADRs: 0000035 (the registry reads the waiting status from Claude Code session files).
- Components: `registry` owns `sessions.json` and reads the session files. `cli` implements `tui.Backend` and `ccl list`. `tui` draws the rows and imports no other package.
- Session files: a sample of this machine's files holds `statusUpdatedAt` as a 13-digit number. The agent read key names and types only.
