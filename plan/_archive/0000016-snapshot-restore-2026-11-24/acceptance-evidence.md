# Acceptance evidence - 0000016-snapshot-restore

## Checks

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 90.7% statement coverage. The gate needs 80%.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- The pack suite ran in a clean clone of the final commit. It had 58 failing suites, all inherited from the base commit, and 0 new.
- Self-corrections: 1. Execution verification found a blank first line in the `ccl restore` output for a job with no sessions. A test pins the fix.

## Security

No critical, high, or medium finding. The register accepts two low findings (S-001 and S-002). The report is `security-report.md`.

## Execution

The agent built `ccl` and ran its snapshot, restore, usage, lock, and schema paths against a temporary home. The success paths with sessions ran against fakes. A fault test stops the job at each of its 8 write and call points and checks that each session opens once. The real-window run and the macOS CI job are not-verifiable locally.

## Docs edit pass

The changed docs are `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md`, and the changelog. The pass took 1 cycle, and `prose-check.mjs` exits 0.
