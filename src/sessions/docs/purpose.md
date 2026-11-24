# Purpose: sessions

The `sessions` component opens one Claude Code session in a Terminal window with Remote Control on. It records the session in the registry.

## Responsibilities

- Refuse a folder that is missing or holds no `.git`.
- Pick the session name and apply the name rule `^[A-Za-z0-9._-]+$` with at most 64 characters.
- Open a window that runs `claude --session-id {uuid} --name {name} --remote-control {name}`.
- Record a `running` entry through the registry API.
- Close the window if the registry write fails.

## Not responsible for

- Listing, closing, or resuming sessions.
- Resolving a short repo name. The `cli` component does that with `repos`.
- Reading the folder-trust state.
- Writing `sessions.json` except through the registry API.

## Layout

| Path | Holds |
|------|-------|
| `src/sessions/open.go` | `Opener`, the folder check, and the name rule |
| `src/sessions/open_test.go` | The requirement tests |
