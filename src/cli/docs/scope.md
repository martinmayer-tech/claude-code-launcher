# Scope: cli

## In scope

- The `ccl` entry point, the command registry, and the doctor skeleton.
- The doctor levels, the system checks, and the probe checks.
- The `ccl install`, `ccl uninstall`, and `ccl probe` command files.

## Out of scope

- Session logic. The `sessions` component holds it.
- Homebrew packaging.

## Deferred

- The `plutil` gate finds no file until step 9 adds a plist. The `osacompile` gate compiles the two terminal scripts.
