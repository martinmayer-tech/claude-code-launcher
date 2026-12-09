## Acceptance evidence

- Checks: `go test -race ./...`, `golangci-lint run ./...`, `govulncheck ./...`, `scripts/coverage-gate.sh 80` (92.2%), and `scripts/file-gates.sh .` all pass. The clean-clone suite passes. Self-corrections: 0.
- Security: no critical or high finding. See `plan/current/security-report.md`.
- Execution: the script compiles. A missing window exits with error -1719. Raising a real window is not-verifiable here and the human repeats it. See `plan/current/verification-report.md`.
- Docs edit pass: `prose-check.mjs check` on the changed docs exits 0 on the first cycle.
- Baseline: 0 inherited failures, 0 new.
