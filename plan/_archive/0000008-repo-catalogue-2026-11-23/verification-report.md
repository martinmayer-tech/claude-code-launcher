# Verification report - 0000008-repo-catalogue

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it on macOS against temporary folders. It set `HOME` to a temporary folder for each run. It started no service.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | Ran `CCL_ROOTS={a} ccl repos` with a config that lists `{b}` | verified | The list shows repos from `{a}` only. |
| REQ-001 AC-2 | Wrote a config with one root and ran `ccl repos` with no `CCL_ROOTS` | verified | The list shows repos from the config root and the alias. |
| REQ-001 AC-3 | Ran `ccl repos` with no config and no `CCL_ROOTS` | verified | stdout `no repos found under {home}/d`, exit 0 |
| REQ-002 AC-1 | Ran `ccl repos` on a root with three git folders, a plain folder, and a worktree | verified | The list holds the three git folders and the worktree. The plain folder is absent. |
| REQ-002 AC-2 | The root held a child with `.git` as a file | verified | The child `wt` appears in the list. |
| REQ-002 AC-3 | Ran `ccl repos --json` | verified | One JSON object with `roots` and `repos`, exit 0 |
| REQ-003 AC-1 | Ran `ccl repos app-web` beside `app-api` and `app-web` | verified | The exact name resolves, exit 0 |
| REQ-003 AC-2 | Ran `ccl repos cat` | verified | `catalogue` resolves, exit 0 |
| REQ-003 AC-3 | Ran `ccl repos app` and `ccl repos --json app` | verified | Exit 1. stderr names `app-api` and `app-web` with their paths. With `--json`, stderr holds `{"error":...}`. |
| Brief: same name under two roots | Ran `ccl repos app-api` with two roots that each hold `app-api` | verified | Exit 1. stderr names both paths. |
| Brief: unknown name | Ran `ccl repos zzz` | verified | Exit 1 |
| Brief: name rule | Ran `ccl repos ../x`, `a/b`, and `..` | verified | Exit 2 each time |
| Brief: bad config | Wrote `{` to the config and ran `ccl repos` | verified | Exit 1. stderr names the file. |
| Brief: macOS CI job passes | Needs a GitHub Actions run | not-verifiable | The first CI run on the PR checks it. The chart marks it `CI`. |

The run found one defect. An alias for a repo that sits under a root lost its alias name. The agent fixed it test-first, and the build log records the rework.

Local gate results:

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `govulncheck ./...` found no vulnerability.
- `go test -race ./...` passed with 98.6% statement coverage.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
