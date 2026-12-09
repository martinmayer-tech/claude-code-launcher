## Acceptance evidence

- Checks: `go test -race ./...`, `golangci-lint run ./...`, `govulncheck ./...`, `gofumpt -l .`, `scripts/coverage-gate.sh 80` (92.1%), and `scripts/file-gates.sh .` all pass. The clean-clone `go test ./...` passes. Self-corrections: 0.
- Security: no critical or high finding. See `plan/current/security-report.md`.
- Execution: the built `ccl` binary failed on an untrusted folder with `--json` and with no terminal. It named the folder, asked no question, opened no window, and left `~/.claude.json` alone. A yes answer on a real Terminal window is not-verifiable here, so the human repeats it. See `plan/current/verification-report.md`.
- Docs edit pass: `prose-check.mjs check` exits 0 on the whole repo.
- Baseline: 0 inherited failures, 0 new.
