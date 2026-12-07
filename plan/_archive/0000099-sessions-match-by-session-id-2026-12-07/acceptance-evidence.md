---
title: "Acceptance evidence - 0000099-sessions-match-by-session-id"
summary: "CI results, security findings, and execution evidence for the PR."
---
# Acceptance evidence

## Checks

- `go test -race ./...` passes in every package, 705 tests. Coverage is 92.1% against the 80% gate.
- `golangci-lint run ./...` reports 0 issues. `gofumpt -l src` lists no file.
- `govulncheck ./...` finds no vulnerability.
- `scripts/file-gates.sh .` and `prose-check.mjs check` pass.
- A clean clone of `HEAD` passes `go test ./...`. The baseline file lists no failure.
- Self-corrections: 2. The `registry` tests and the `cli` fakes needed a session id on the process line.

## Security

No critical or high finding. See `plan/current/security-report.md`.

## Execution

Eight criteria verified. The `ccl install --no-probe` run on a scratch registry dropped the `hub` entry and kept `api`. See `plan/current/verification-report.md`.

Not verified: `ccl list` against a live Terminal. The session-id match runs against a fake process lister in tests.

## Docs edit pass

Changed docs: 8 files. The pass took 1 cycle and made no change. `prose-check.mjs check --files` exits 0.
