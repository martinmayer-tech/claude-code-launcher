# Quirks: registry

- The component schema has no Go package value for an input type. `component.yml` uses `http` and says so in the description.
- The process lister reads `ps -t {tty} -o command=` and counts only command lines that contain `claude`. A login shell can outlive claude on the tty, so a plain process count would report `running` for an ended session.
- A crash between the temp write and the rename can leave a `sessions.json.tmp-*` file. Load ignores it. A failed write in a live process removes its temp file.
- `Reconcile` computes statuses from a snapshot and applies them by name. An entry that a caller adds during the reconcile keeps its status until the next reconcile.
