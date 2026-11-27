# Interface contract: projects

## Go API

| Name | Use |
|------|-----|
| `ClaudeJSONPath(home)` | Returns `{home}/.claude.json`. |
| `CheckTrusted(claudeJSON, folder)` | Returns nil when the folder's own entry has `hasTrustDialogAccepted: true`. Any other result returns an error that wraps `ErrNotTrusted`. |
| `Store{Dir}` | The projects folder. |
| `Store.Add(name, path)` | Creates the project folder and its `path` file. Returns `ErrInvalidName` or `ErrExists`. |
| `Store.Get(name)` | Returns one `Project`, or `ErrInvalidName` or `ErrNotFound`. |
| `Store.List()` | Returns the projects sorted by name. A missing folder gives an empty list. |
| `Store.Remove(name)` | Deletes the project folder. Returns `ErrInvalidName` or `ErrNotFound`. |
| `ValidName(s)` | Reports whether `s` matches `^[A-Za-z0-9._-]+$` and holds 255 characters or fewer. |

## Trust rule

1. Read the file. A missing or unreadable file fails and names the file.
2. Find the `projects` key. A missing key fails and names the file and the key.
3. Look up the folder path, then its symlink-resolved path. A trusted parent does not count.
4. Pass only when the entry has `hasTrustDialogAccepted: true`.

## Command line

| Call | Result |
|------|--------|
| `ccl project add {path} [--name {name}]` | Checks trust, writes the project, opens the first session. Exit 1 if the trust check, the name, or the open fails. An open failure keeps the project. Exit 2 for a usage error. |
| `ccl project list` | One `name  path` line per project. Exit 0. |
| `ccl project list --json` | `{"projects":[{"name","path"}]}`. Exit 0. |
| `ccl project remove {name}` | Deletes the project folder and keeps the repo. Exit 1 for an unknown name. Exit 2 for a bad name. |
