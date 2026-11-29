# Acceptance evidence - 0000064-standard-cli-help

- Checks: `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes `go test ./...`. Coverage is 91.3%.
- Self-corrections: 0.
- Security: no critical or high findings. See `plan/current/security-report.md`.
- Execution: every one of the 16 commands answered `--help`, `-h`, and `help {command}` with exit 0. `ccl project add . --help` created no `Library` folder. A real Terminal window stays not-verifiable here.
- Docs edit pass: 0 cycles, `prose-check.mjs` exit 0 on 7 changed docs.
- Inherited failures: none.
