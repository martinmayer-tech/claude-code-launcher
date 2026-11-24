# Quirks: install

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- An ad-hoc signature changes with each build. macOS may ask for the Automation grant again after a new install.
- The hub probe runs `claude -p`, so it needs a logged-in Claude Code and takes up to 120 seconds. The other two probes take up to 30 seconds.
- A probe that times out may only mean the human has not clicked the macOS prompt yet. The next run finds the grant.
- Uninstall deletes the whole data folder, including the session registry, unless the human passes `--keep-data`.
- No agent has run the three probes on a real Mac. The human runs `ccl doctor` after delivery and records the result.
