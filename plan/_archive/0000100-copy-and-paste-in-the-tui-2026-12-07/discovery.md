---
title: "Discovery - 0000100-copy-and-paste-in-the-tui"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000100-copy-and-paste-in-the-tui

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000100-copy-and-paste-in-the-tui`, cut by the driver from the initiative branch at 13975b4 |
| Skills inbox | empty |
| Track | light |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.27.3`
- Prior features (`plan/_archive/`): the latest is 0000099, sessions match by session id (2026-12-07).
- Component map: `tui` owns the model, keys, and `Backend` interface. `cli` implements `Backend` in `src/cli/tui_backend.go`.
- Paste: `src/tui/field.go` handles key presses only. `src/tui/model.go` handles no paste message.
- Key clash: `keys.Close` binds `c`. `onKey` applies it in every pane. It asks for a second `c` to confirm. The chart row binds `c` to copy in both panes.
- Session id gap: `tui.Session` holds no session id. `registry.Entry` holds `SessionID`.
- Repo instructions: `agent-permissions.md`, `grep-tests-before-moving-files.md`.
