# Verification report - 0000065-tui-bubbletea-v2

The agent built `ccl` with `go build ./src/cli/cmd/ccl`. It ran the timing script and the TUI in a pseudo terminal that never answers a terminal query. The TUI run used a temporary `HOME`, so it touched no real registry.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 of REQ-001: no v1 module | `TestReq001NoV1ModuleInGoMod` and `TestReq001NoV1ImportInTheSource` | verified | `go.mod` and every Go file name no v1 path. |
| AC-2 of REQ-001: fast start-up | `python3 scripts/time-start.py` on the old and the new build | verified | Old build: 5.0 to 5.2 seconds for each command. New build: 0.003 to 0.2 seconds, and the slowest of six runs was 0.011 seconds in the last pass. |
| AC-1 of REQ-002: tests pass on v2 | `go test -race ./...` | verified | Every package passes. No assertion changed. |
| AC-2 of REQ-002: same frames | `TestCaptureFrames` before and after, then `diff` of the text with colour codes stripped | verified | All 11 states match. |
| TUI starts and quits on v2 | `ccl tui --no-motion` in a pseudo terminal, then the `q` key | verified | The first frame showed after 0.24 seconds. The program entered and left the alternate screen and exited 0. |
| AC-1 of REQ-003: paired images | `freeze` v0.2.2, installed with `go install github.com/charmbracelet/freeze@latest` | verified | 22 PNG images in `plan/current/screenshots/`, one before and one after for each of 11 states. The font draws the spinner glyph as a box in `after-lists.png`. The text frames in `plan/current/screenshots/ansi/` hold the true glyph. |
