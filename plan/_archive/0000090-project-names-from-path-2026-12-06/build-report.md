---
title: "Build report: 0000090-project-names-from-path"
summary: "Assessment of the run."
---
# Build report: 0000090-project-names-from-path

**Run speed:** standard

| Phase | Agents | Tiers | Wall clock (minutes) |
|-------|--------|-------|----------------------|
| P0 | 0 | primary | 0 |
| P1 | 0 | primary | 0 |
| P2 | 4 | 3 cheaper, 1 primary | 5 |
| P3 | 1 | primary | 1 |
| P4 | 0 | primary | 0 at the P4 block |

- **Parallelism:** none. Each unit in the concurrency plan depends on the one before it.
- **Self-corrections:** 1, on REQ-003. A read of the view code at plan time would have avoided it.
- **Departure:** the archive step ran `git rm` with `-f`, because the build log held uncommitted lines. The agent copied the folder first.
- **Improvement, P1:** read the code that draws a message that a requirement names.
- **Improvement, P2:** log the `Rework:` line when the second attempt starts.

Postmortems: plan/postmortems/2026-12-06-hidden-status-line.md

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 1 (REQ-003) | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 121 (run 47598811773) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | cheaper | 1 | 0 |
| content | inline | 5 | 0 |
| unclassified | unclassified | 0 | 1 |

Retrospective: plan/retrospectives/0000090-project-names-from-path-2026-12-06.md
