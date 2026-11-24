# Quirks: repos

- The component schema has no library value for an input type. `component.yml` uses `http` and says so in the description.
- A `.git` file counts as a repo, so a git worktree appears in the list.
- The scan reads one level only. A repo two levels down needs its own root or an alias.
