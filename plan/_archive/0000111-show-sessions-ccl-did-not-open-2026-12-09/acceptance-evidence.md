## Acceptance evidence

- Checks: `go test -race ./...`, `golangci-lint run ./...`, `govulncheck ./...`, `gofumpt -l .`, `scripts/coverage-gate.sh 80` (92.1%), and `scripts/file-gates.sh .` all pass. The clean-clone `go test ./...` passes. Self-corrections: 0.
- Security: no critical or high finding. See `plan/current/security-report.md`.
- Execution: the built `ccl` binary showed only the session of a project folder as `external`. It held no other field, wrote no `sessions.json`, and refused `ccl close external-{pid}` with exit 1. `enter` on a real Terminal window is not-verifiable here, so the human repeats it. See `plan/current/verification-report.md`.
- Docs edit pass: `prose-check.mjs check` exits 0 on the whole repo.
- Baseline: 0 inherited failures, 0 new.
