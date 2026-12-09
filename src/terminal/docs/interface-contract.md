# Interface contract: terminal

## Go API

| Name | Use |
|------|-----|
| `Terminal` | The interface with `Open` and `Close`. |
| `Lister` | The interface with `List(ctx) ([]Window, error)`. `AppleScript` and `Fake` implement it. |
| `Sender` | The interface with `Send(ctx, Window, text) error`. `AppleScript` and `Fake` implement it. |
| `Focuser` | The interface with `Focus(ctx, Window) error`. `AppleScript` and `Fake` implement it. |
| `Open(ctx, OpenRequest) (Window, error)` | Write a launcher, open a window, and return its id, tty, title, and launcher path. |
| `Close(ctx, Window) error` | Close the window by id and remove its launcher. If `Window.Launcher` is empty and the title is `ccl:{name}:{uuid}` with a valid UUID, remove `launcher-{uuid}.sh`. |
| `List(ctx)` | Return each Terminal window with its id, tty, and custom title. `Fake` returns its open windows, or `ListErr`. |
| `Send(ctx, Window, text)` | Type one line into the window's tab. The text holds 1 to 255 characters and no control character. `Fake.Send` records it and runs `OnSend`. |
| `Focus(ctx, Window)` | Bring the window to the front and make Terminal the active app. `Fake.Focus` records the window id, and `Fake.Focused` lists them. A missing window returns `ErrWindowNotFound`. |
| `AppleScript{Dir, Runner, Timeout, NewID}` | The real adapter. `Dir` is required. |
| `Fake{Dir, NewID}` | An in-memory Terminal that writes real launchers and opens no window. |
| `PruneLaunchers(dir, keep, olderThan)` | Remove each regular file `launcher-{uuid}.sh` in `dir` whose uuid is outside `keep` and whose modification time is before `olderThan`. Return the removed paths and the first removal error. A missing folder is not an error. |
| `LauncherUUID(title)` | Return the uuid at the end of a `ccl:{name}:{uuid}` title. |
| `Title(name, uuid)` | Build `ccl:{name}:{uuid}`. |
| `NewUUID()` | Return a random version 4 UUID. |

## OpenRequest

| Field | Meaning |
|-------|---------|
| `Name` | The window name, 1 to 255 characters, with no control character. |
| `Dir` | The working folder. The launcher changes into it. |
| `Command` | The program that the launcher runs with `exec`. |
| `Args` | The arguments of `Command`. Each reaches it as one argument. |

## Errors

| Error | Cause |
|-------|-------|
| `ErrInvalid` | A bad request, a bad window id, or a launcher folder that others can access. |
| `ErrTimeout` | A call outlived its timeout. The default is 15 seconds. |
| `ErrPermission` | AppleScript error -1743. The message names the Automation setting. |
| `ErrWindowNotFound` | The window does not exist. Close and Focus return it for AppleScript error -1728 or -1719. |

A cancelled caller context returns `context.Canceled`. Any other failure returns the script name, the exit status, and the osascript message.

## Files

| Path | Mode | Holds |
|------|------|-------|
| `{Dir}` | `0700` | The launcher folder |
| `{Dir}/launcher-{uuid}.sh` | `0700` | One launcher per window. `Close` removes it. `Open` keeps it after a parse failure or a timeout. |
| `{Dir}/open.applescript`, `{Dir}/close.applescript`, `{Dir}/list.applescript`, `{Dir}/send.applescript`, `{Dir}/focus.applescript` | `0600` | Copies of the embedded scripts. |

## Process call

`/usr/bin/osascript {Dir}/open.applescript {launcher} {title}`, `/usr/bin/osascript {Dir}/close.applescript {window id}`, `/usr/bin/osascript {Dir}/list.applescript`, `/usr/bin/osascript {Dir}/send.applescript {window id} {text}`, and `/usr/bin/osascript {Dir}/focus.applescript {window id}`. The Go code runs no shell. `close.applescript` runs one fixed `ps` and `kill` command and holds no caller value.
