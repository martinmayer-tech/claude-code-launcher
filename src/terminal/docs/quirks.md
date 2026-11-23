# Quirks: terminal

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- No agent has run the real-Terminal contract. Both AppleScript files compile with `osacompile`, but no unattended run has driven Terminal.
- `open.applescript` takes the front window after `do script`. A window that opens in another order would return the wrong id. The real contract run checks this.
- Terminal may ask to confirm when a window still runs a process. The close script passes `saving no`, which skips only the save prompt.
- The Go doc formatter rewrites a doubled single quote in a comment. Comments avoid that form.
