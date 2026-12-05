# Acceptance evidence: 0000091-install-stamps-the-version

- **Checks:** every check passed in a clean clone:
  - `go test -race ./...` and the 80% coverage gate, at 92.1%
  - `gofumpt`, `golangci-lint`, `govulncheck`, `go vet`, and `go build`
  - `scripts/file-gates.sh`, the backlog index, pack facts, and prose

   The local full suite counted 671 test passes and no failure. Self-corrections: 0. The pack suite did not run, as the chart directs.
- **Security:** no critical or high finding. Two low findings, one of them accepted by design (`scripts/install.sh:21`).
- **Execution:** `scripts/install.sh --no-probe` with a temporary `HOME` installed a binary that printed `ccl 0.25.0`, the newest tag. A `dev` binary printed the warning in text and JSON and exited 0. The Automation probes did not run.
- **Missing programs:** none.
- **Docs edit pass:** one cycle. It changed `docs/user-guide.md`, the new ADR, and the changelog. `prose-check.mjs check` exits 0.
