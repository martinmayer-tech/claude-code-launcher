# Quirks: terminal

- The component schema has no `library` value for an input type. `component.yml` uses `http` and says so in the description.
- An agent ran the real-Terminal contract on 2026-11-25 with `CCL_E2E=1`. All subtests passed and no window stayed open.
- Inside a `tell application "Terminal"` block, `tab` names the tab class. The scripts join fields with `character id 9`.
- `open.applescript` takes the front window after `do script`. A window that opens in another order would return the wrong id. The real contract run checks this.
- Terminal asks to confirm when a window still runs a process, and the question blocks the close. `close.applescript` first sends a hangup to every process on the window's tty with `ps` and `kill`, then closes the window. Closing a window ends its programs. The script then checks that the window is gone and fails with `window stayed open` if a confirm sheet blocked the close.
- `list.applescript` reads ids, ttys, and titles in three bulk Apple events. It reads them again, up to 3 times, if a window closes during the read, and then fails. The call took under 1 second with 14 windows open, against 29 seconds with 9 windows before.
- After a parse failure or a timeout, `Open` keeps the launcher so that Terminal can still start it. `Close` removes it by the title uuid. See ADR 0000019.
- `PruneLaunchers` removes only `launcher-{uuid}.sh` regular files with a valid uuid. It follows no symlink. See ADR 0000023.
- Closing a window that no longer exists returns error -1719 on real Terminal. The adapter maps it, and -1728, to `ErrWindowNotFound`.
- `send.applescript` uses `do script ... in tab`. Terminal runs that text as a typed line, so a program that reads the tab's input receives it.
- The Go doc formatter rewrites a doubled single quote in a comment. Comments avoid that form.
