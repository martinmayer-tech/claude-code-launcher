# Acceptance evidence - 0000066-tui-piyo-and-waiting

- Checks: `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes. Coverage is 91.3%.
- Self-corrections: 0.
- Security: no critical or high findings. See `plan/current/security-report.md`.
- Execution: in a pseudo terminal, `u` asks for confirmation, the footer lists `u update`, and `x` cancels. A model test shows the egg `( ◯ )` and then the chick `( •ө• )`.
- Waiting state: Claude Code 2.1.332 reports `waiting` in `~/.claude/sessions/{pid}.json`. The registry reads it, and one registry entry on this Mac matched a file by `sessionId`. No live waiting session was available, so a real `waiting` run is not verifiable here.
- Images: 15 PNG images in `plan/current/screenshots/`, rendered by `freeze` v0.2.2. The font shows the glyph `｡` as a box.
- Docs edit pass: 0 cycles, `prose-check.mjs` exit 0 on 5 changed docs.
- Inherited failures: none.
