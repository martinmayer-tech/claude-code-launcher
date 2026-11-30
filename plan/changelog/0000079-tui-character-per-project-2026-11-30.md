# Changelog (0000079-tui-character-per-project, 30 Nov 2026)

**Feature:** More animation for the TUI characters
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- Each character gains frames. Happy Mochi plays an idle action on each burst: a blink, bounce, glance, yawn, or stretch. Sleepy and dizzy Mochi end each loop pass with an idle action. Hamu, Piyo, and the wave gain frames.
- A status change plays a transition on the row. Mochi falls asleep when a session starts waiting, wakes when it runs again, and waves when it exits.
- Each row picks its pose from a hash of the session name, so the rows move out of step.
- The right pane draws a 6 line sprite of the selected session's character above the folder line. It shows Hamu or Piyo while a snapshot, a restore, or an update runs. It hides below 24 rows or 80 columns.
- `BlinkInterval` rises from 3 to 8 seconds, because a burst lasts about 3 seconds.
- The step replaces the chart's character for each project with more animation, on the human's request on 2026-11-30.

## Why

On 2026-11-30 the human said the characters are fun. They asked for more animation of the existing characters, drawn bigger and more expressive. They did not want a character for each project.

## Deviations

- The chart's `Cast` row asked for six characters and a hash of the project name. The queue item `step-3-more-animation` replaced it.
- The sprites use ASCII glyphs, because the `freeze` font draws `ᴗ`, `ω`, and `｡` as boxes. The one-line faces keep those glyphs.

## Validation results

- `go vet`, `golangci-lint`, and `go test ./...` pass.
- 17 `freeze` images in `screenshots/` of the run archive show the sprites and the transitions. They also show the rows out of step. The font draws the `｡` glyph of the one-line faces as a box, but the captured text is right.

## Skipped phases

None.
