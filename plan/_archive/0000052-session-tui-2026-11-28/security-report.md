# Security report - 0000052-session-tui

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| Three new modules and their requirements widen the supply chain surface | `go.mod`, `THIRD_PARTY_LICENSES.md` | Low | The build pins exact versions and links 20 modules, all MIT or BSD-3-Clause. `govulncheck` reports 0 affected calls. `TestReq007LicenceFileNamesEveryLinkedModule` fails when a linked module has no licence row. `TestReq004GoModDirectRequiresAreApproved` fails on an unapproved direct require. Mitigated. |
| A module-level advisory, GO-2026-5024, names `golang.org/x/sys` v0.38.0 | `go.mod` | Low | The advisory covers `golang/x/sys/windows`. The macOS build links no such code, and `govulncheck` reports no call. Accepted. A step that raises `golang.org/x/sys` needs a new approval. |
| A close key press ends a session by accident | `src/tui/model.go` `onKey` | Low | A close needs a second `c`. Any other key cancels. `TestReq003CloseNeedsTwoPresses` and `TestReq003AnotherKeyCancelsTheClose` cover it. Mitigated. |
| The TUI starts with no terminal and a script waits for input | `src/cli/cli.go` `Run`, `src/cli/tui.go` `runTUI` | Low | `ccl` with no arguments prints help unless standard output is a character device. `ccl tui` fails with exit 1 for a pipe. `defaultStartTUI` also checks standard input. Mitigated. |
| A project or session name reaches a command | `src/cli/tui_backend.go` | Low | The backend calls `projectByName`, `resolveRepo`, and the `Closer`, which apply the name rule before any path join. The TUI builds no path and runs no shell. Mitigated. |
| Terminal escape text in a session name or title reaches the screen | `src/tui/view.go` | Low | The registry and project store enforce the name rule `^[A-Za-z0-9._-]+$`. A past session title comes from a transcript that the same user wrote. Lip Gloss writes the text as is, so a title with escape bytes could change the display. Accepted. |
| The refresh runs `osascript` every 2 seconds | `src/cli/tui_backend.go` `Sessions` | Low | The chart accepted the cost. The call is read only. Accepted. |
| Credential handling | whole change | none | The change reads no token and writes none. |

## Risk register cross-check

- R-001 (supply chain surface): mitigated by pins, the licence file, and the vulnerability scan.
- R-002 (refresh cost): the code leaves it open by design.
- R-003 (coverage): mitigated. Statement coverage is 89.9%.
- R-004 (no terminal): mitigated by the terminal check.

## Top actions before production

None.
