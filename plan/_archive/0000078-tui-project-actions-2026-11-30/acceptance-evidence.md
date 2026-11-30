# Acceptance evidence - 0000078-tui-project-actions

- Checks: `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes. Coverage is 91.8%.
- Self-corrections: 0.
- Security: no critical or high findings. See `plan/current/security-report.md`.
- Execution: the built binary renamed a project and exited with the right codes. In a pseudo terminal, the TUI added, renamed, and removed projects, toggled Remote Control, filtered, showed help, and took mouse clicks and wheel moves. The store matched each step.
- Images: eight `freeze` images in `screenshots/` of the run archive show the new states. The font draws the `｡` glyph as a box, and the captured text is right.
- Docs edit pass: 1 cycle, 1 edit, `prose-check.mjs` exit 0 on 4 changed docs.
- Inherited failures: none.
- Not verified: `enter`, `o`, and `r` open a real Terminal window. Only the fake-backend test covers them. The real run did not read the session counts or the `filter:` line from the screen.
- Deviation: the prompt uses a `field` type, not `textinput`, because `textinput` imports an unlisted module.
