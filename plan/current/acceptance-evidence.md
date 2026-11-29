# Acceptance evidence - 0000065-tui-bubbletea-v2

- Checks: `gofumpt`, `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes. Coverage is 91.3%.
- Self-corrections: 0.
- Security: no critical or high findings. See `plan/current/security-report.md`.
- Execution: `ccl --help` and `ccl project list` took 5.0 to 5.2 seconds before the port and 0.003 to 0.2 seconds after. The TUI starts and quits on v2 in a pseudo terminal.
- Layout: 11 TUI states render the same text before and after the port.
- Images: 22 PNG images in `plan/current/screenshots/`, rendered by `freeze` v0.2.2. The font shows the spinner glyph as a box.
- Docs edit pass: 0 cycles, `prose-check.mjs` exit 0 on 5 changed docs.
- Inherited failures: none.
