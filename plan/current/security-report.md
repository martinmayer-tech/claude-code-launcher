# Security report - 0000079-tui-character-per-project

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| A session name feeds a hash | `src/tui/characters.go` `seedOf` | Low | The hash picks a pose and reads no file. The name never reaches a path or a command. Mitigated. |
| Session names print inside the sprite pane | `src/tui/layout.go` `rightContent` | Low | The step prints the same names as before. The sprite holds only constant strings. |
| The step adds timers | `src/tui/model.go` `withTimers` | Low | The burst and the transitions run on the existing animation timer, which stops when nothing animates. |
| The step adds no module | `go.mod`, `go.sum` | none | `govulncheck` reports no vulnerability. |
| Credential handling | whole change | none | The change reads and writes no token and no file. |

## Risk register cross-check

- R-001 (sprite lines shift the click rows): mitigated. The sprite lives in `rightContent`, and `TestReq005AClickStillHitsTheRightRowWithTheSprite` clicks a row.
- R-002 (a glyph draws as a box in `freeze`): partly open. The sprites use ASCII. The one-line faces still draw `｡`, `ᴗ`, and `ω` as boxes in the images. The PR notes the gap.
- R-003 (more timers wake the program too often): mitigated. The animation timer stops when the burst or the transition ends.

## Top actions before production

None.
