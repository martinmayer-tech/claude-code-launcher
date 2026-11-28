# Quirks: projects

- The component schema has no library value for an input type. `component.yml` uses `http` and says so in the description.
- The trust check never trusts a parent folder, so a folder inside a trusted parent still needs its own entry.
- Claude Code owns `~/.claude.json`. A layout change there makes the check refuse every folder until `ccl` updates.
