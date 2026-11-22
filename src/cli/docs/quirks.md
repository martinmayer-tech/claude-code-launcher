# Quirks: cli

- The component schema has no `cli` value for an input type. `component.yml` uses `http` and says so in the description.
- `gate-write` ignores a Component Paths entry with no slash. `design.md` writes root files as `./go.mod`.
- The version defaults to `dev`. The release build sets it with a linker flag.
