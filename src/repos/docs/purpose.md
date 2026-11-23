# Purpose: repos

The `repos` component finds the git repos on this machine and resolves a short name to exactly one of them. It refuses a name that matches none or more than one.

## Responsibilities

- Read `~/.ccl/repos.json` and apply the roots rule.
- Scan the first level of each root for folders that hold `.git`.
- Resolve a name by exact match, then by unique prefix.
- Enforce the name rule `^[A-Za-z0-9._-]+$`.

## Not responsible for

- Writing the config file.
- Opening a session.
- Importing another component.

## Layout

| Path | Holds |
|------|-------|
| `src/repos/names.go` | The name rule |
| `src/repos/config.go` | The config file and the roots rule |
| `src/repos/scan.go` | The `Repo` type and the scan |
| `src/repos/resolve.go` | Resolution and its errors |
