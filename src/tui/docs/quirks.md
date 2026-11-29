# Quirks: tui

- The component schema has no library value for an input type. `component.yml` uses `http` and says so in the description.
- Every frame of a character holds trailing spaces so that all frames share one width. A test measures them with `go-runewidth` under a non-East-Asian condition. A terminal in an East Asian locale can draw `×`, `•`, and `●` two columns wide and shift a row.
- Sleepy Mochi marks a `waiting` session. An `exited` session shows the still face `(-_-)`.
- `UpdateStatus` counts only a job that started at or after the key press, so the file of an earlier job never ends the wait. A TUI that starts while a job runs shows no Piyo.
- The footer label for the tab key reads `switch`, so the footer with `u update` still shows `q quit` at 100 columns.
- `freeze` draws `｡` as a box in its default font, and its border shifts on the wide `－`. The captured text is right.
- The tests drive the model with messages and need no terminal.
- Bubble Tea v1 queried the terminal colour in its package `init`. Every `ccl` command then waited up to 5 seconds in a terminal that doesn't answer. Bubble Tea v2 queries only when the TUI starts. In a silent pseudo terminal, `ccl --help` and `ccl project list` now finish in under 0.5 seconds. The slowest run took 0.2 seconds. Warm runs take 0.003 seconds. `scripts/time-start.py` runs the check.
- Bubble Tea v2 writes colour codes to the screen text even with no terminal. The tests read the screen through a `text()` helper that strips the codes.
- `capture_test.go` writes the text of each TUI state when you set `CCL_CAPTURE_DIR` and `CCL_CAPTURE_PREFIX`. It is a dev tool for the before and after images.
- The footer uses fixed colours. The default help styles use adaptive colours, which make the renderer query the terminal again.
- The refresh reconciles the registry and prunes no launcher. `ccl list` and `ccl close` prune.
- A resume waits up to 10 seconds to confirm that the session stays up. The status line says so while it waits.
