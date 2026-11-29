# Quirks: tui

- The component schema has no library value for an input type. `component.yml` uses `http` and says so in the description.
- Every frame of a character holds trailing spaces so that all frames share one width. A test measures them with `go-runewidth` under a non-East-Asian condition. A terminal in an East Asian locale can draw `×`, `•`, and `●` two columns wide and shift a row.
- A sleepy Mochi marks an exited session, because the registry has no waiting-for-input status.
- The tests drive the model with messages and need no terminal.
- Bubble Tea queries the terminal for its background colour when the program starts. This runs in every `ccl` command on a terminal, because the library does it in its package `init`. A terminal that doesn't answer delays the start by up to 5 seconds. Terminal.app answers at once.
- The footer uses fixed colours. The default help styles use adaptive colours, which make the renderer query the terminal again.
- The refresh reconciles the registry and prunes no launcher. `ccl list` and `ccl close` prune.
- A resume waits up to 10 seconds to confirm that the session stays up. The status line says so while it waits.
