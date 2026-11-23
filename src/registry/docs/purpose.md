# Purpose: registry

The `registry` component owns `sessions.json`. It records every session `ccl` opened and keeps the record true after a closed window, a crash, or a reboot.

## Responsibilities

- Load and save the session file with folder mode `0700` and file mode `0600`.
- Write each change through a temp file under an `flock` lock.
- Add, update, remove, and list entries by name.
- Reconcile each entry against live windows and the process table.

## Not responsible for

- Opening, listing, or closing a session. Later commands do that.
- Reading Terminal windows. Step 2's adapter supplies the window lister.
- Setting the hub flag from a command. Step 10 does that.
- Any third-party Go module.

## Layout

| Path | Holds |
|------|-------|
| `src/registry/registry.go` | Types, options, and the entry API |
| `src/registry/store.go` | Read, lock, and atomic write |
| `src/registry/reconcile.go` | The listers and `Reconcile` |
