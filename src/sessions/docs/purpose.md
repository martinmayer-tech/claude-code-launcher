# Purpose: sessions

The `sessions` component opens one Claude Code session in a Terminal window. It turns Remote Control on only when the request asks. It records the session in the registry. It also closes sessions, one at a time or all together.

## Responsibilities

- Refuse a folder that is missing or holds no `.git`.
- Pick the session name and apply the name rule `^[A-Za-z0-9._-]+$` with at most 64 characters.
- Open a window that runs `claude --session-id {uuid} --name {name}`, and add `--remote-control {name}` only when `Request.RemoteControl` is true.
- Record a `running` entry, with its `remoteControl` value, through the registry API.
- Close the window if the registry write fails.
- Check the tty of an entry before a close, so that the close types nothing into another program.
- Close a session with `/exit`, then `SIGTERM` after 15 seconds, then the window, and mark the entry `exited`.
- Close every session except the hub and any entry that already reads `exited`.
- Adapt the terminal's window list to the registry's `WindowLister`.

## Not responsible for

- Printing the list. `ccl list` reconciles through the registry.
- Resuming sessions.
- Resolving a project name. The `cli` component does that with `projects`.
- Reading the folder-trust state.
- Writing `sessions.json` except through the registry API.

## Layout

| Path | Holds |
|------|-------|
| `src/sessions/open.go` | `Opener`, the folder check, and the name rule |
| `src/sessions/open_test.go` | The open tests |
| `src/sessions/close.go` | `Closer`, the tty check, the close timeline, and `CloseAll` |
| `src/sessions/process.go` | The `ps` reader, the session-id match, the `SIGTERM` sender, the clock, and `WindowSource` |
| `src/sessions/close_test.go` | The close, close-all, and list-adapter tests |
