# Scope: cli

## In scope

- The `ccl` entry point, the command registry, and the doctor skeleton.

## Out of scope

- Session logic. The `sessions` component holds it.
- Homebrew packaging.

## Deferred

- The `plutil` gate finds no file until step 9 adds a plist. The `osacompile` gate compiles the two terminal scripts.
