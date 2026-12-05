# Purpose: projects

The `projects` component checks that Claude Code trusts a folder. It also owns the project folders under the `ccl` data folder. A `ccl` project is a local folder that Claude Code trusts. It differs from Projects in the Claude apps.

## Responsibilities

- Read `~/.claude.json` and pass a folder only when its own `projects` entry has `hasTrustDialogAccepted: true`.
- Add, get, list, and remove a project as one folder with a `path` file.
- Read and set the Remote Control setting in the `remote-control` file. Off is the default.
- Find a project by its folder path.
- Read and set the projects folder in the `root` file. `~/d` is the default.
- Build the default project name from a folder path.
- Enforce the name rule `^[A-Za-z0-9._-]+$` before any path join.

## Not responsible for

- Writing `~/.claude.json`.
- Opening a session.
- Importing another component.

## Layout

| Path | Holds |
|------|-------|
| `src/projects/names.go` | The name rule |
| `src/projects/trust.go` | The trust check |
| `src/projects/store.go` | The project store and its errors |
| `src/projects/root.go` | The projects folder setting and the default name rule |
