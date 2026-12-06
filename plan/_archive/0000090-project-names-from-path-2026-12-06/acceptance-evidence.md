# Acceptance evidence: 0000090-project-names-from-path

- **Checks:** every check passed in a clean clone:
  - `go test -race ./...` and the 80% coverage gate, at 92.1%
  - `gofumpt`, `golangci-lint`, and `govulncheck`
  - `scripts/file-gates.sh`, the backlog index, pack facts, and prose

  The local full suite counted 688 test passes and no failure. Self-corrections in P3: 0. The pack suite did not run, as the chart directs.
- **Security:** no critical or high finding. One low finding, accepted (`src/cli/project.go`, printed paths). One informational finding, mitigated.
- **Execution:** all eight acceptance criteria verified by running the built `ccl` with a temporary `HOME`, including two `ccl tui` runs under `expect`.
- **Missing programs:** none.
- **Docs edit pass:** one cycle. It changed the user guide, the architecture overview, the component registry, the decisions index, the new ADR, and the changelog. `prose-check.mjs check` exits 0.
- **Deviation:** the TUI shows a failed default name on a line above the open prompt, because the prompt hides the status line (`src/tui/view.go`).
