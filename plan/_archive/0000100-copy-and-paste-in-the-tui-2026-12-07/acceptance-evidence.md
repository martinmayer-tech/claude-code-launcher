---
title: "Acceptance evidence - 0000100-copy-and-paste-in-the-tui"
summary: "CI results, security findings, and execution evidence for the PR."
---
# Acceptance evidence

## Checks

- `go test -race ./...` passes in every package, 741 tests. Coverage is 92.3% against the 80% gate.
- `golangci-lint run ./...` reports 0 issues. `gofumpt -l .` lists no file.
- `govulncheck ./...` finds no vulnerability.
- `scripts/file-gates.sh .` and `prose-check.mjs check` pass.
- A clean clone of `HEAD` passes `go test ./...`. The baseline file lists no failure.
- Self-corrections: 3.
  - A direct `x/ansi` require failed the approved-requires test.
  - A click in the footer changed the pane focus.
  - One test waited on the real refresh timer.

## Security

No critical or high finding. See `plan/current/security-report.md`.

## Execution

Twelve criteria verified. In a pseudo terminal, a bracketed paste filled the path prompt and a drag over `ccl` put `ccl` on the macOS clipboard. See `plan/current/verification-report.md`.

Not verified: Terminal.app itself. `ctrl+v` covers a terminal that sends no paste event.

## Docs edit pass

Changed docs: 5 files. The pass took 1 cycle and made 1 edit, in the `tui` row of `docs/component-registry.md`. `prose-check.mjs check --files` exits 0.
