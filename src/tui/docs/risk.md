# Risk: tui

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | The three charmbracelet modules widen the supply chain surface | Exact versions in `go.mod`, `govulncheck` in CI, and `THIRD_PARTY_LICENSES.md`. |
| R-002 | The 2-second refresh runs `osascript` on each tick | The chart accepted the cost. The refresh runs only while the TUI runs. |
| R-004 | A kaomoji glyph measures differently in `go-runewidth` and in Terminal | Pad each character to one width and test every frame. |
| R-005 | Animation timers keep the program busy while idle | A timer starts only while a character animates, and tests count the timers. |
| R-003 | A close key press ends a session by accident | A close needs a second press of `c`. Any other key cancels. |
