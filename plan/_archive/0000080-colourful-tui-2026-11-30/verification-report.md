# Verification report - 0000080-colourful-tui

The agent built `ccl` with `go build ./src/cli/cmd/ccl`. It ran `ccl tui` in a pseudo terminal with a temporary `HOME`, so no real registry changed. It ran once with `NO_COLOR` unset and once with it set. Sessions need real Terminal windows, so the session-based criteria rest on model tests and captured frames.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 of REQ-001: one place for colours | `TestReq001TheColourLiteralsLiveInTheThemeFile` | verified | No `src/tui` file other than `theme.go` holds a colour literal. |
| AC-2 of REQ-001: light variant | `TestReq001ALightBackgroundSwitchesTheTheme` and the `light-*` images | verified | A white background message switches the theme, the footer, and the character colours. |
| AC-3 of REQ-001: dark default | `TestReq001ADarkThemeIsTheDefault` | verified | A new model holds the dark theme. |
| AC-1 to AC-3 of REQ-002: header | `TestReq002*` and the real TUI | verified | The real screen showed `ccl dev`. Tests read the version, both counts, empty lists, and the border row. |
| AC-1 to AC-3 of REQ-003: borders and bar | `TestReq003*` | verified | The accent and muted border codes swap with focus. The bar fills the inner width and sets its background again after a face and a badge. |
| AC-1 to AC-3 of REQ-004: badges | `TestReq004*` | verified | Running, waiting, and exited draw on green, amber, and grey. Another status draws muted. |
| AC-1 to AC-3 of REQ-005: footer | `TestReq005*` | verified | Key names take the accent colour, the light accent follows a light answer, and the footer fits 80 columns. |
| AC-1 to AC-3 of REQ-006: plain mode | `TestReq006*` and the real TUI with `NO_COLOR=1` | verified | The real screen held no colour code. The model test finds the same text with and without colour. |
| AC-1 of REQ-007: request after start | `TestReq007InitAsksForTheBackgroundColour` and the real TUI | verified | The real run sent the background query once the TUI started. |
| AC-2 of REQ-007: no package init | `TestReq007NoPackageInitQueriesTheTerminal` | verified | No `src/tui` file declares `func init`. |
| AC-3 of REQ-007: help timing | `scripts/time-start.py` on the built binary | verified | `ccl --help` slowest run 0.192 s, limit 0.5 s. |
| Images of both variants | `freeze` v0.2.2 | verified | 13 images in `screenshots/` show the dark, light, and plain states. |
| Glyphs in Terminal | none | not-verifiable | The agent can't see Terminal's font. |
| Reverse video in plain mode | none | not-verifiable | `freeze` draws no reverse video, so only the escape codes in the model test show it. |
| Real running session colours | none | not-verifiable | A running session needs a Terminal window and its grant. Model tests and captured frames cover it. |
