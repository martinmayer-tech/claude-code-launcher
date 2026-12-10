# Acceptance evidence - 0000119-project-rows-show-the-git-branch

- Checks: `gofumpt`, `golangci-lint` (0 issues), `govulncheck` (no finding), `go test -race ./...`, the coverage gate (92.2%), the file gates, and a clean-clone `go test ./...` pass. Self-correction cycles: 0.
- Security: no critical or high finding. One medium: a repository `filter` setting can run during `git status` (`src/cli/project_git.go:97`).
- Execution: all five acceptance criteria verified with a built binary on real repositories. See the verification report.
- Missing programs: none.
- Docs edit pass: one cycle, two fixes in the changelog, `prose-check.mjs` exit 0.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `src/cli/project_git_test.go` |
| REQ-002 | `src/tui/branch_test.go` |
