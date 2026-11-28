# Changelog (0000055-tui-animated-characters, 28 Nov 2026)

**Feature:** Animated kawaii characters in the TUI
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- Each session row in the TUI starts with a kaomoji character. Mochi smiles and blinks for a running session, sleeps for an exited one, and is dizzy for a lost one.
- Neko trots along the project row while a session opens. Hamu puffs its cheeks in the status line during a snapshot or restore. A closed session waves and fades.
- A timer runs only while a character animates. A 3-second blink timer runs while a session runs.
- `ccl --no-motion` and `ccl tui --no-motion` show static faces and start no timer.
- `ccl motion [on|off]` prints or sets a `motion` setting. The `projects` component stores it in a file beside the `projects/` folder.
- ADR-0000029 records the frame lists and the on-demand timers. ADR-0000030 records the motion setting.

## Why

The human wants the TUI to feel playful and to show each state at a glance. The animation costs no idle timer and has an off switch.

## Deviations

- The design defers Piyo the chick and a waiting-for-input state. The TUI has no update action and the registry has no waiting status. Sleepy Mochi shows an exited session.
- `go-runewidth` is now a direct requirement in `go.mod` because the width test imports it. It already linked as an indirect module, so the build gains no module. `src/cli/gates_test.go` allows it.
- The tests passed on their first run, so the build log holds no separate RED run.
- The step links no `harmonica` module, because frame lists give every motion.

## Validation results

- `gofumpt`, `golangci-lint`, and `govulncheck` pass. `go test -race ./...` passes. Coverage is 90.4%.
- A clean clone passes `go test ./...`.
- `ccl tui` ran in a pseudo terminal and cycled sleepy Mochi. `--no-motion` and `ccl motion off` showed a static face. A real Terminal window stays not-verifiable in an unattended session.

## Skipped phases

None.
