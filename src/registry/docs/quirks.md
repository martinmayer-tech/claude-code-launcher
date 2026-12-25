# Quirks: registry

- The component schema has no Go package value for an input type. `component.yml` uses `http` and says so in the description.
- The process lister reads `ps -t {tty} -o command=`. A login shell can outlive claude on the tty, so a plain process count would report `running` for an ended session.
- An entry with a session id counts a command line only when it runs `claude` with that id. Terminal restarts hand the same tty names to new windows, so a tty match alone marked a stale entry `running`. An entry with no id keeps the old rule, and a command line that contains `claude` counts.
- The process lister rejects an empty tty and a tty that starts with `-`, so a stored value never acts as a `ps` flag. The entry then reads `unknown`.
- A crash between the temp write and the rename can leave a `sessions.json.tmp-*` file. Load ignores it. A failed write in a live process removes its temp file.
- The `waiting` status comes from `~/.claude/sessions/{pid}.json`, which Claude Code writes and the registry never writes. The reader decodes only `sessionId` and `status`. A missing folder, a bad file, or another status leaves `running`. The file format is not a documented Claude Code interface, so a later release can change it.
- `External` reads the same session files as the `waiting` status. It decodes `pid`, `sessionId`, `cwd`, `status`, and `statusUpdatedAt` and no other field. It skips a file that does not decode, one with an empty `sessionId` or `cwd`, and one whose `pid` is not alive. A reused pid can show a stale session until the file goes. The status is `waiting` when the file says so and `running` otherwise.
- `statusUpdatedAt` counts only as a positive whole number of Unix milliseconds. Any other value gives no start time and keeps the session.
- A waiting entry of `ccl` starts its wait at `updatedAt`. Any later write to the entry, such as a tty change, restarts the wait.
- `Reconcile` computes statuses from a snapshot and applies them by name. An entry that a caller adds during the reconcile keeps its status until the next reconcile.
- `ccl install` calls `RemoveByRepoPath` for the old hub folder. If `sessions.json` is unreadable, install fails with the registry error after it copies the binary.
- If the first reconcile after a boot cannot list windows or processes, a live entry reads `unknown` and keeps its old `updatedAt`. The next good check that finds the session exited sets the restart flag when that time is before the boot.
- `External` lets only a live entry hide a session id. A session that only an `exited` entry holds shows as external.
- A failed check leaves an `exited` entry as it is. Without that rule, an old exited row would read `unknown` and then gain the restart flag.
- A resume inside Claude Code keeps the command line of the process, such as `claude --session-id {X}`, and writes the new session id `{Y}` to `~/.claude/sessions/{pid}.json`. `External` and `Reconcile` match that file to an entry by the tty of its process. The `PIDProber` reads the tty and command line with `ps -o tty=,command= -p {pid}`.
- A session file on the tty of a live entry is not an external session. `Reconcile` stores its session id in the entry and keeps the entry live, even when the command line names the old id. An exited entry never takes an id. It returns to live only when the session file on its tty names its own id. If a live row already holds that id, or a later exited row also qualifies, the other rows stay `exited`. A claude that a person starts later on the reused tty of a live row takes that row's id until the row reads `exited`.
- A failed probe, a tty of `??`, or a process that does not run claude leaves the session file external and the entry unchanged.
