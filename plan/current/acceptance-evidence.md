---
title: "Acceptance evidence - 0000121-reopen-sessions-after-a-restart"
summary: "Checks, security findings, and observed behaviour."
---
# Acceptance evidence - 0000121-reopen-sessions-after-a-restart

## Checks

| Check | Result |
|-------|--------|
| `gofumpt`, `golangci-lint`, `file-gates.sh`, archetype gates | pass |
| `go test -race ./...` | pass |
| Coverage gate | 92.3% of 80% |
| Clean clone `go test ./...` | pass |
| `govulncheck` | fails on GO-2026-7038, inherited from the base commit |

Self-correction cycles in P3: 0.

## Security

No critical or high finding. One medium finding is open: the Go standard library issue at go1.27.4.

## Observed behaviour

- A built `ccl` showed `exited (restart)` for the two entries older than the boot, and `exited` for the newer one.
- The TUI named 2 ended sessions at the first load. `R` named why each did not reopen.
- Not verifiable: a successful reopen into a real window, a failed boot read, and a real reboot.

## Docs edit pass

One cycle changed four docs. `prose-check.mjs` exits 0.
