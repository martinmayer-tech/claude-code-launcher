# Quirks: sessions

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- The command reports `awaitsTrust: true` every time, because no readable trust state exists.
- The component does not watch the window. A `claude` that exits at once leaves a `running` entry until the registry reconciles it.
- A suffix can take the name past 64 characters. The rule applies to the name before the suffix.
- No agent has run a real `ccl open`. The human records that run.
