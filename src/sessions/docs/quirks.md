# Quirks: sessions

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- The command reports `awaitsTrust: true` every time, because no readable trust state exists.
- The component does not watch the window. A `claude` that exits at once leaves a `running` entry until the registry reconciles it.
- A suffix can take the name past 64 characters. The rule applies to the name before the suffix.
- No agent has run a real `ccl open`, `ccl list`, or `ccl close`. The human records that run.
- The package keeps its own `ps` reader and session-id match. Importing `resume` would add a dependency from `sessions` to `resume`.
- The close refuses on any non-shell program when no claude process names the session. A tab that runs an unknown program blocks the close until the user ends it.
- An exited entry finds its window by window id and title, never by tty. If its window got a new id, the close marks the entry and leaves the window open.
- A window that Terminal no longer lists skips `/exit`. The close then goes straight to `SIGTERM` for a session that still runs.
