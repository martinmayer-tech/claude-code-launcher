## Acceptance evidence

- Checks: `go test -race ./...`, `golangci-lint run ./...`, `govulncheck ./...`, `gofumpt -l .`, the coverage gate (91.9%), the file gates, and the clean-clone `go test ./...` pass. Self-corrections: 2.
- Security: no critical or high finding. Four low findings, two of them accepted. See the security report.
- Execution: the built binary passed the group add, list, remove, rename, remove-project, and error checks. A `ccl open --group` that opens real windows is not-verifiable in an unattended run. A test with the fake terminal covers it. The human runs it once.
- Docs edit pass: one cycle on five files under `docs/`, and `prose-check.mjs check` exits 0.
- Baseline: 0 inherited failures, 0 new.
