# Quirks: resume

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- The transcript fields come from local files that Claude Code wrote. No public spec exists. A `-p` run carries `entrypoint` `sdk-cli`. A format change can show a `-p` run in the list.
- `{repo}` is a folder path. The command expands `~` and follows symbolic links. Step 4 adds aliases.
- A healthy resume takes 10 seconds, because the command watches the window for that long before it reports success.
- A session whose `claude` never starts within 10 seconds counts as failed, the same as an early exit. A slow shell start can cause this.
- The open check matches a process whose first word is `claude`, or `node` that runs a `claude-code` script. A claude binary under another name looks closed.
- No agent has run a real `claude --resume`. The human records that run.
- The reader takes the session id from the file name. A resumed session can hold records with an older `sessionId`, so the file name is the safe source.
