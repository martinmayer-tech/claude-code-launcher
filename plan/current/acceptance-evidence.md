# Acceptance evidence - 0000077-project-add-config-only

- Checks: `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes. Coverage is 91.3%.
- Self-corrections: 0.
- Security: no critical or high findings. See `plan/current/security-report.md`.
- Execution: the built binary added a project, exited 0, printed the `ccl open` hint, and opened no window. `ccl list` then printed `no sessions`.
- Docs edit pass: 1 cycle, 1 edit, `prose-check.mjs` exit 0 on 2 changed docs.
- Inherited failures: none.
- Not verified: the contract row in `src/projects/docs/interface-contract.md` rests on a read of the file.
