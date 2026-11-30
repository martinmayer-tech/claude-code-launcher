# Acceptance evidence - 0000079-tui-character-per-project

- Checks: `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes. Coverage is 92.1%.
- Self-corrections: 0.
- Security: no critical or high findings. See `plan/current/security-report.md`.
- Execution: in a pseudo terminal at 100 by 30 cells, the built TUI started with no session, showed the details pane, and drew no sprite. Model tests cover the bursts, the transitions, the row offsets, the sprite pane, and the hide rule.
- Images: 17 `freeze` images in `screenshots/` of the run archive show the sprites, the poses, the transitions, and the rows out of step. The font draws `｡`, `ᴗ`, and `ω` of the one-line faces as boxes. The sprites use ASCII and draw cleanly.
- Docs edit pass: 1 cycle, 3 edits, `prose-check.mjs` exit 0 on 5 changed docs.
- Inherited failures: none.
- Not verified: a running session in a real Terminal window, and Terminal's own glyph drawing.
- Deviation: the queue item `step-3-more-animation` replaced the chart's `Cast` row and the step 3 criterion. `BlinkInterval` rose from 3 to 8 seconds.
