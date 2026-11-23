# Scope: cli

## In scope

- The `ccl` entry point, the command registry, and the doctor skeleton.

## Out of scope

- Every real command. Later steps add them.
- Homebrew packaging.

## Deferred

- The `plutil` gate finds no file until step 9 adds a plist. The `osacompile` gate compiles the two terminal scripts.
