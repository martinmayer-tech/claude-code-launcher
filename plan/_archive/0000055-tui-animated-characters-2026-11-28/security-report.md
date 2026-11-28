# Security report - 0000055-tui-animated-characters

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| The `motion` file path joins the data folder with a fixed name | `src/projects/store.go` `motionPath` | Low | The path uses no user input. A project name can't collide with it. Mitigated. |
| The `motion` file holds untrusted text | `src/projects/store.go` `Motion` | Low | The code reads one value and compares it with `off`. Any other text means on. Mitigated. |
| The setting file leaks to other users | `src/projects/store.go` `writeAtomic` | Low | The write goes through a temp file with mode 0600 and a rename. `TestReq005FileIsPrivateAndLeavesNoTemp` covers it. Mitigated. |
| `go-runewidth` moves from indirect to direct | `go.mod` | Low | The module already linked, so the build gains no module. `govulncheck` reports 0 affected calls. Mitigated. |
| A timer keeps the program busy while idle | `src/tui/model.go` `withTimers` | Low | A timer starts only while a character animates, and tests count the timers. Mitigated. |
| Credential handling | whole change | none | The change reads and writes no token. |

## Risk register cross-check

- R-001 (glyph width): mitigated by padded frames and the width tests.
- R-002 (idle timers): mitigated by on-demand timers and tests.
- R-003 (coverage): mitigated. Statement coverage is 90.4%.

## Top actions before production

None.
