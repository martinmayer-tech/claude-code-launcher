# Interface contract: registry

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/registry`. It ships no `ccl` command.

## Go API

| Name | Use |
|------|-----|
| `Open(dir, opts...)` | Returns a handle. It touches no file until a call needs one. |
| `DefaultDir()` | Returns `~/Library/Application Support/ccl`. |
| `List()` | Returns every entry sorted by name. A missing file gives an empty list. |
| `Add(Entry)` | Adds an entry. Fails with `ErrInvalidName` or `ErrExists`. Sets both timestamps and defaults the status to `unknown`. |
| `Update(name, fn)` | Applies `fn` to the entry. Name and `createdAt` stay fixed. Fails with `ErrNotFound`. |
| `Remove(name)` | Deletes the entry. Fails with `ErrNotFound`. |
| `Reconcile()` | Sets each status from live windows and processes, stores it, and returns the entries. Fails with `ErrNoWindowLister` if no lister is set. |

## Options

| Option | Use |
|--------|-----|
| `WithClock(func() time.Time)` | Sets the clock. The default is `time.Now`. |
| `WithWindowLister(WindowLister)` | Sets the source of live windows. Required for `Reconcile`. |
| `WithProcessLister(ProcessLister)` | Sets the source of process command lines. The default runs `ps -t {tty} -o command=`. |

## Interfaces

| Interface | Method |
|-----------|--------|
| `WindowLister` | `Windows() ([]Window, error)` with `Window{ID, Title, TTY}` |
| `ProcessLister` | `Commands(tty string) ([]string, error)` |

## Reconcile rules

| Window found | Process with `claude` on the tty | Status |
|--------------|----------------------------------|--------|
| yes | yes | `running` |
| no | yes | `window-lost` |
| yes or no | no | `exited` |
| any | lister error, or no tty known | `unknown` |

A window matches an entry by tty, then by window id, then by a title that contains the entry name.

## Errors

`ErrSchemaVersion`, `ErrExists`, `ErrNotFound`, `ErrInvalidName`, and `ErrNoWindowLister`. Test them with `errors.Is`.
