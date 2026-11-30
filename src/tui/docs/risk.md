# Risk: tui

Overall risk level: medium.

| ID | Risk | Mitigation |
|----|------|-----------|
| R-001 | The three charm.land modules widen the supply chain surface | Exact versions in `go.mod`, `govulncheck` in CI, and `THIRD_PARTY_LICENSES.md`. |
| R-002 | The 2-second refresh runs `osascript` on each tick | The chart accepted the cost. The refresh runs only while the TUI runs. |
| R-004 | A kaomoji glyph measures differently in `go-runewidth` and in Terminal | Pad each character to one width and test every frame. |
| R-005 | Animation timers keep the program busy while idle | A timer starts only while a character animates, and tests count the timers. |
| R-006 | Click rows drift from the drawn rows | One geometry function in `layout.go` serves the view and the hit test, and a test clicks each row. |
| R-007 | A remove key press deletes a project by accident | A remove needs a `y`. Any other key cancels. The sessions keep running. |
| R-003 | A close key press ends a session by accident | A close needs a second press of `c`. Any other key cancels. |
