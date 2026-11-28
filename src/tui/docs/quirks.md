# Quirks: tui

- The component schema has no library value for an input type. `component.yml` uses `http` and says so in the description.
- The tests drive the model with messages and need no terminal.
- Bubble Tea queries the terminal for its background colour when the program starts. This runs in every `ccl` command on a terminal, because the library does it in its package `init`. A terminal that doesn't answer delays the start by up to 5 seconds. Terminal.app answers at once.
- The footer uses fixed colours. The default help styles use adaptive colours, which make the renderer query the terminal again.
- The refresh reconciles the registry and prunes no launcher. `ccl list` and `ccl close` prune.
- A resume waits up to 10 seconds to confirm that the session stays up. The status line says so while it waits.
