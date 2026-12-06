---
title: "Discovery - 0000092-script-renders-the-tui-images"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000092-script-renders-the-tui-images

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000092-script-renders-the-tui-images`, cut by the driver from the initiative branch at 5e516e6 |
| Skills inbox | empty |
| Track | light |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.26.0`
- Prior features (`plan/_archive/`): the latest is 0000091, install stamps the release version (2026-12-05).
- Constraining ADRs: none for a dev script.
- Component map: `tui` owns the screen and the `TestCaptureFrames` dev tool in `src/tui/capture_test.go`.
- Capture names: `TestCaptureFrames` writes `{prefix}-{state}.ansi`. The colour states start with `dark-` or `light-`.
- Renderer: `freeze` v0.2.2 sits at `~/go/bin/freeze`. The CI workflow does not install it.
- Earlier images: 13 PNG files of 900 by 560 pixels in the 0000080 archive.
- Repo instructions: `agent-permissions.md`, `grep-tests-before-moving-files.md`.
