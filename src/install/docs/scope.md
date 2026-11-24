# Scope: install

## In scope

- The binary at `~/.local/bin/ccl`, and its signature.
- `Install` and `Uninstall`, and the empty-folder cleanup.
- The three Automation probes and the probe result file.

## Out of scope

- Homebrew packaging of `ccl`.
- A notarised build.
- Sleep management. The human's own `caffeinate` keeps the Mac awake.
- The doctor checks that the `cli` component owns.

## Deferred

- The result of the three probes on a real Mac. The human runs `ccl doctor` after delivery.
