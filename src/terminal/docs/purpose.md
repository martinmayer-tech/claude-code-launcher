# Purpose: terminal

The `terminal` component opens and closes visible Terminal.app windows. Each window runs a private launcher script that starts Claude Code.

## Responsibilities

- Define the `Terminal` interface that later steps call, and the `Lister` and `Sender` interfaces.
- Open a window through a fixed AppleScript file and return its id, tty, and title.
- Write each launcher script with mode `0700` and quote every value.
- Close a window by id and remove its launcher. If the window has no launcher path, find the launcher from the title uuid.
- List the open windows with their id, tty, and title.
- Type one line into a window.
- Time out each call and map osascript errors to named errors.
- Offer a fake for tests and one contract suite.

## Not responsible for

- Any `ccl` command. The `cli` component registers them.
- Deciding whether a window may close. The `sessions` component checks the tty first.
- Session state. The registry component holds it.
- Terminal emulators other than Terminal.app.
- Any third-party Go module.

## Layout

| Path | Holds |
|------|-------|
| `src/terminal/terminal.go` | The interface, the types, the errors, and request validation |
| `src/terminal/launcher.go` | The launcher writer and the shell quoting |
| `src/terminal/osascript.go` | The AppleScript adapter, the runner, and the error mapping |
| `src/terminal/fake.go` | The fake Terminal, with `List`, `Send`, and a record of typed lines |
| `src/terminal/scripts/` | `open.applescript`, `close.applescript`, `list.applescript`, and `send.applescript` |
