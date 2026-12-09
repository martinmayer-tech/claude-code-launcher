## Acceptance evidence

- Checks: `go test -race ./...`, `golangci-lint run ./...`, `govulncheck ./...`, `gofumpt -l .`, `scripts/coverage-gate.sh 80` (92.3%), and `scripts/file-gates.sh .` all pass. The clean-clone `go test ./...` passes. Self-corrections: 0.
- Security: no critical or high finding. See `plan/current/security-report.md`.
- Execution: the built `ccl` binary dropped the old exited entry, pruned the rest on `--prune`, and refused an unknown flag with exit 2. The `x` key on a real screen is not-verifiable here and the human repeats it. See `plan/current/verification-report.md`.
- Docs edit pass: `prose-check.mjs check` exits 0 on the whole repo.
- Baseline: 0 inherited failures, 0 new.
