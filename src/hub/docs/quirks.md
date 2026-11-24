# Quirks: hub

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- The hub test uses the process table, because no real window lister exists yet. A hub whose window closed but whose tty still runs `claude` counts as running.
- `--resume` fails when the hub has no saved conversation. The window shows the error and the entry stays. Step 11 restarts the hub.
- Every start rewrites the three hub files. A hand edit in the hub folder does not survive.
- The update status file format belongs to step 9. The hub prints the text as it finds it, cleaned and cut at 4096 bytes.
- No agent has run a real `ccl hub start`. The human records that run, and the check that `close --all` prompts.
