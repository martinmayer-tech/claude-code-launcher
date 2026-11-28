# Verification report - 0000055-tui-animated-characters

The agent built `ccl` with `go build ./src/cli/cmd/ccl` and ran it with a temporary `HOME`. A pseudo terminal answered the terminal queries that Bubble Tea sends at start-up. A real Terminal window stays not-verifiable in an unattended session.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1 Tick messages give the frame sequence for each state | CLI in a pseudo terminal with two seeded sessions, plus `TestReq002*` | verified | `ccl tui` drew sleepy Mochi and cycled `(－ω－) zZz` and `(－ω－) z` for the exited sessions. Tests cover the other states. |
| AC-2 With `--no-motion` the model schedules no tick | CLI with `--no-motion`, with `ccl motion off`, and `TestReq003MotionOffSchedulesNoTimer` | verified | The flag run and the setting run drew no `zZz` frame. The test counts zero timers. After `ccl motion on` the run drew `zZz` again. |
| AC-3 Every frame has one column width | `TestReq004*` with `go-runewidth` | verified | Every frame of each character, and each Neko lane position, measures the same. `go-runewidth` and `lipgloss.Width` agree on every frame. |
| `ccl motion` command | CLI | verified | `ccl motion` printed `motion on`, `ccl motion off` wrote the file, and `ccl motion maybe` exited 2. |
| Neko, Hamu, bye wave on a real terminal | none | not-verifiable | Opening, snapshot, and close need a real Terminal window. Model tests cover each. |
