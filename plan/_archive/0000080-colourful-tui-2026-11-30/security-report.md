# Security report - 0000080-colourful-tui

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| The TUI sends a terminal query | `src/tui/model.go` `Init` | Low | `tea.RequestBackgroundColor` writes one fixed query. The reply sets a dark flag and nothing else. A silent terminal changes nothing. |
| `NO_COLOR` read from the environment | `src/tui/model.go` `New` | Low | The code tests the value for empty and never prints or stores it. |
| Colour stripper reads screen text | `src/tui/theme.go` `stripColour` | Low | A fixed regular expression runs over text that the model built. It reads no file and no input. |
| The step adds no module | `go.mod`, `go.sum` | none | `govulncheck` reports no vulnerability. |
| Credential handling | whole change | none | The change reads and writes no token and no file. |

## Risk register cross-check

- R-001 (a reset ends the bar early): mitigated. `TestReq003TheBarSurvivesTheResetOfAFaceAndABadge` reads the codes.
- R-002 (header or badge moves the click rows): mitigated. The header keeps its one line and blank line, and the click tests pass unchanged.
- R-003 (a glyph draws as a box in `freeze`): open. No system font holds `ᴗ`, `ω`, and `｡`. The PR notes the gap.

## Top actions before production

None.
