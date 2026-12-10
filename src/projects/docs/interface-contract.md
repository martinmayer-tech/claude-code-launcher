# Interface contract: projects

## Go API

| Name | Use |
|------|-----|
| `ClaudeJSONPath(home)` | Returns `{home}/.claude.json`. |
| `CheckTrusted(claudeJSON, folder)` | Returns nil when the folder's own entry has `hasTrustDialogAccepted: true`. Any other result returns an error that wraps `ErrNotTrusted`. |
| `Store{Dir}` | The projects folder. |
| `Store.Add(name, path)` | Creates the project folder and its `path` file. Returns `ErrInvalidName` or `ErrExists`. |
| `Store.Get(name)` | Returns one `Project` with its `RemoteControl` setting, or `ErrInvalidName` or `ErrNotFound`. |
| `Store.SetRemoteControl(name, on)` | Writes `on` or `off` to the project's `remote-control` file through a temp file and a rename. Returns `ErrInvalidName` or `ErrNotFound`. |
| `Store.Motion()` | Returns false only when the `motion` file beside the projects folder holds `off`. A missing or unreadable file means on. |
| `Store.SetMotion(on)` | Writes `on` or `off` to the `motion` file through a temp file and a rename, and creates the data folder if it is missing. |
| `Store.Notify()` | Returns false only when the `notify` file beside the projects folder holds `off`. A missing or unreadable file means on. |
| `Store.SetNotify(on)` | Writes `on` or `off` to the `notify` file through a temp file and a rename, and creates the data folder if it is missing. |
| `Store.Root(home)` | Returns the projects folder, or `{home}/d` with no `root` file. A file that cannot be read, or holds no absolute path, is an error. |
| `Store.SetRoot(path)` | Writes an absolute path to the `root` file through a temp file and a rename. |
| `DefaultName(root, folder)` | A folder below `root` gives its relative path with hyphens. Any other folder gives its own name. It compares the given paths, then the resolved ones. The result may fail `ValidName`. |
| `Store.ByPath(path)` | Returns the project whose folder is `path`. It compares the given and the resolved path. The bool is false when none matches. |
| `Store.List()` | Returns the projects sorted by name. A missing folder gives an empty list. |
| `Store.Rename(oldName, newName)` | Moves the project folder in place and keeps its path and setting. Rewrites the name in every group. Returns `ErrInvalidName`, `ErrNotFound`, or `ErrExists`, and changes nothing on those errors. |
| `Store.Remove(name)` | Deletes the project folder and drops the name from every group. Returns `ErrInvalidName` or `ErrNotFound`. |
| `Store.AddGroup(name, projects)` | Saves a new group and keeps one copy of a repeated name. Returns `ErrInvalidName`, `ErrGroupExists`, or `ErrNotFound`, names each one, and then writes nothing. |
| `Store.Group(name)` | Returns the project names in the saved order, or `ErrInvalidName` or `ErrGroupNotFound`. |
| `Store.Groups()` | Returns every `Group` sorted by name. A missing folder gives an empty list. |
| `Store.RemoveGroup(name)` | Deletes the group and keeps its projects. Returns `ErrInvalidName` or `ErrGroupNotFound`. |
| `ValidName(s)` | Reports whether `s` matches `^[A-Za-z0-9._-]+$` and holds 255 characters or fewer. |

## Remote Control rule

`Project.RemoteControl` is true only when the `remote-control` file holds the text `on`. A missing file, an unreadable file, or any other text means off. No fault turns Remote Control on.

## Trust rule

1. Read the file. A missing or unreadable file fails and names the file.
2. Find the `projects` key. A missing key fails and names the file and the key.
3. Look up the folder path, then its symlink-resolved path. A trusted parent does not count.
4. Pass only when the entry has `hasTrustDialogAccepted: true`.

## Command line

| Call | Result |
|------|--------|
| `ccl project add {path} [--name {name}]` | Checks trust and writes the project. Without `--name`, the name comes from `DefaultName`. It starts no session. Run `ccl open {name}` for that. For an untrusted folder, `cli` may offer to open Claude Code there and wait for the flag. See `src/cli/docs/interface-contract.md`. Prints `Added project {name} ({path}). Run 'ccl open {name}' to start a session.` With `--json`, prints `{"name","path"}`. Exit 1 if the trust check or the name fails. Exit 2 for a usage error. |
| `ccl project root [path]` | Prints the projects folder. With a path, saves that existing folder first. With `--json`, prints `{"root"}`. Exit 1 for a missing folder or a bad `root` file. Exit 2 for a usage error. |
| `ccl project list` | One `name  path  remote-control on\|off` line per project. Exit 0. |
| `ccl project list --json` | `{"projects":[{"name","path","remoteControl"}]}`. Exit 0. |
| `ccl project set {name} remote-control on\|off` | Writes the setting. Exit 1 for an unknown name. Exit 2 for a bad name, key, or value. |
| `ccl motion [on\|off]` | Prints or writes the `motion` setting. Exit 2 for another argument. |
| `ccl notify [on\|off]` | Prints or writes the `notify` setting. With `--json`, prints `{"notify"}`. Exit 2 for another argument. |
| `ccl project rename {old} {new}` | Renames the project folder in place. Exit 1 for an unknown or taken name. Exit 2 for a bad name or the wrong argument count. |
| `ccl project remove {name}` | Deletes the project folder and keeps the repo. Exit 1 for an unknown name. Exit 2 for a bad name. |

## Motion rule

`Store.Motion` returns false only when the `motion` file holds the text `off`. A missing file, an unreadable file, or any other text means on. The file sits beside the `projects/` folder, so no project name can collide with it.

## Notify rule

`Store.Notify` returns false only when the `notify` file holds the text `off`. A missing file, an unreadable file, or any other text means on. The file sits beside the `motion` file.
