# Verification Report - 0000119-project-rows-show-the-git-branch

Setup: a built `ccl` binary, a temporary `HOME`, and four temporary folders. The TUI ran in a pseudo-terminal at 100 and 60 columns.

| Requirement | Criterion | Method | Outcome | Observation |
|-------------|-----------|--------|---------|-------------|
| REQ-001 | AC-1 parser | `TestReq001ParseGitStatus*` and the real runs below | verified | Real `git` gave `main` dirty and a short hash for a detached head |
| REQ-001 | AC-2 list column | `ccl project list`, with and without `--json` | verified | `main*`, `dirty: true`, and a blank branch for a plain folder |
| REQ-002 | AC-1 rows | TUI screen | verified | `dirty main *`, and the plain folder row shows no branch |
| REQ-002 | AC-2 repeat read | Branch switch while the TUI ran | verified | The row changed to `topic *` within 13 seconds |
| REQ-002 | AC-3 long branch | TUI screen at 100 columns | verified | The row ends `feat/a-very-lon…` on one line |
