# Quirks: hub

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- The hub test uses the process table, because no real window lister exists yet. A hub whose window closed but whose tty still runs `claude` counts as running.
- `--resume` fails when the hub has no saved conversation. The window shows the error and the entry stays. The supervisor retries, and the backoff stops it after three starts in ten minutes.
- The supervisor reopens a hub that the human closed on purpose. The human runs `ccl hub agent remove` to stop it.
- The status text `hub unhealthy` goes to `hub-health.json`. `hub.Start` reads `update.json`, which holds the update job status and never that text.
- A run that skips because of the lifecycle lock records no start and changes no file.
- Every start rewrites the three hub files. A hand edit in the hub folder does not survive.
- The update status file format belongs to `lifecycle`. The hub prints the text as it finds it, cleaned and cut at 4096 bytes. The text is the indented JSON of the file, so `ccl hub start` prints several lines.
- No agent has run a real `ccl hub start` or a real launch agent. The human records those runs, and the check that `close --all` prompts.
