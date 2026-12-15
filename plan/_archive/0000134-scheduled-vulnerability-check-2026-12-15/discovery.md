---
title: "Discovery - 0000134-scheduled-vulnerability-check"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000134-scheduled-vulnerability-check

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000134-scheduled-vulnerability-check`, cut from `initiative/0000129-ccl-sessions-stay-accurate`. The step cuts its own branch per I-C Run. |
| Skills inbox | empty |
| Track | light |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.36.0`
- Prior features (`plan/_archive/`): 0000121 to 0000123 and earlier. The latest is 0000123-coverage-gate-refuses-a-terminal (2026-12-10).
- Constraining ADRs: none apply. The step adds a CI file and no Go code.
- Component and data-ownership map: no component owns the workflow file. It reads no data.
- Existing CI: `.github/workflows/go.yml` runs `govulncheck ./...` on pull requests and pushes to `main` and `initiative/**`. It pins `govulncheck@v1.10.0` and the actions by commit.
- Gap: no job runs `govulncheck` on a schedule, so a new advisory shows only when the next PR opens.
- Repo instructions: `agent-permissions.md` and `grep-tests-before-moving-files.md`. The step moves no file.
- Baseline: see `baseline-failures.md`.
