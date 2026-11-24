# Acceptance evidence - 0000018-update-restart

## Checks

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 91.3% statement coverage. The gate needs 80%.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- The pack suite ran in a clean clone of the final code commit. It had 58 failing suites, all inherited from the base commit, and 0 new.
- Self-corrections: 0.

## Security

No critical, high, or medium finding. The register accepts three low findings (S-001 to S-003). The report is `security-report.md`.

## Execution

The agent built `ccl` and ran its usage, help, and `job-run restart` paths against a temporary home. The real `claude --version` and the real `brew list --cask` ran too. The upgrade and the launchd paths ran against fakes, because a real upgrade and a real `launchctl bootstrap` change the host. A real shell started a real `sleep`, and the timeout test confirmed that the group stop ended both. The real `ccl update` through launchd and the macOS CI job are not-verifiable locally.

## Docs edit pass

The changed docs are `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md`, the ADR, and the changelog. The pass took 1 cycle, and `prose-check.mjs` exits 0.
